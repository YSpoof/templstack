package templgen

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// value returns the generated form of a marker with a value: bound when the
// expression reads a signal, static when it does not, because the browser
// would never change it. name is the attribute name argument, or nil; a
// bound attribute takes the template's ctx.
func (r *rewriter) value(call *ast.CallExpr, typeArgs, bound, static string, name, expr ast.Expr) (string, bool) {
	js, ok := r.translate(expr, transpile.KeptIfReactive)
	if !ok {
		return "", false
	}
	text, ok := r.wrapped(expr, js)
	if !ok {
		return "", false
	}
	var args []string
	if name != nil {
		args = append(args, r.text(name))
	}
	if !js.Reactive {
		return r.form(static, typeArgs, append(args, text)...), true
	}
	if name != nil {
		if !r.ctx(call) {
			return "", false
		}
		args = append([]string{"ctx"}, args...)
	}
	args = append(args, strconv.Quote(r.add(js)), text)
	return r.form(bound, typeArgs, append(args, js.CaptureExprs...)...), true
}

// attrName checks the name argument of an attribute marker: a string
// constant that a reactive attribute may have.
func (r *rewriter) attrName(call *ast.CallExpr, name ast.Expr) bool {
	if !r.constantName(name, "attribute name", "title") {
		return false
	}
	v := constant.StringVal(r.pkg.Info.Types[name].Value)
	element := ""
	if el := r.spread(call); el != nil {
		element = el.name
	}
	if problem := attrProblem(v, element); problem != "" {
		r.errorAt(name.Pos(), "attribute "+v+": "+problem)
		return false
	}
	return true
}

// constantName reports whether name is a constant of type string, which
// the generated form can take as it is written and the generator can
// check; it reports the error otherwise.
func (r *rewriter) constantName(name ast.Expr, noun, example string) bool {
	tv := r.pkg.Info.Types[name]
	if basic, ok := types.Unalias(tv.Type).(*types.Basic); ok && tv.Value != nil && tv.Value.Kind() == constant.String &&
		(basic.Kind() == types.String || basic.Kind() == types.UntypedString) {
		return true
	}
	r.errorAt(name.Pos(), "the "+noun+" has to be a constant of type string, such as "+strconv.Quote(example))
	return false
}

// textValues returns the variables that a Text or Effect call is assigned
// to in f, so that rendering one where reactive text cannot stand is found.
func textValues(f *ast.File, info *types.Info) map[types.Object]bool {
	vars := map[types.Object]bool{}
	isText := func(x ast.Expr) bool {
		name := rxCall(info, x)
		return name == "Text" || name == "Effect"
	}
	assign := func(lhs []ast.Expr, rhs []ast.Expr) {
		for i, l := range lhs {
			if id, ok := l.(*ast.Ident); ok && len(rhs) == len(lhs) && isText(rhs[i]) {
				vars[cmp.Or(info.Defs[id], info.Uses[id])] = true
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			assign(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			lhs := make([]ast.Expr, len(n.Names))
			for i, name := range n.Names {
				lhs[i] = name
			}
			assign(lhs, n.Values)
		}
		return true
	})
	delete(vars, nil)
	return vars
}

func (r *rewriter) translate(expr ast.Expr, options ...transpile.Option) (transpile.JS, bool) {
	js, err := transpile.Expr(r.pkg.Fset, r.pkg.Info, r.pkg.Files, expr, append(options, transpile.Sources(r.f.sources))...)
	if err != nil {
		translationErrors(err, expr.Pos(), r.errorAt, r.where)
		return transpile.JS{}, false
	}
	return js, true
}

// wrapped returns the source of expr with each floating-point product the
// translator found wrapped in a conversion to its own type, which keeps the
// Go compiler from fusing it with an addition: the browser never fuses, so
// the server's first render could differ in the last bit.
func (r *rewriter) wrapped(expr ast.Expr, js transpile.JS) (string, bool) {
	inserts, bad := r.productInserts(js)
	if bad != nil {
		r.errorAt(bad.Pos(), "cannot name the type "+types.TypeString(r.pkg.Info.Types[bad].Type, nil)+" here, which the product needs as a conversion; import its package")
		return "", false
	}
	start, end := r.offset(expr.Pos()), r.offset(expr.End())
	edits := make([]edit, len(inserts))
	for i, in := range inserts {
		edits[i] = edit{in.at - start, in.at - start, in.text}
	}
	// A form's Error inside is rewritten too; it holds no product. A
	// resource read is a consumer's, but in a handler or an Effect's
	// function, which the browser runs alone.
	forms := r.innerForms(start, end)
	edits = append(edits, forms...)
	if _, lit := ast.Unparen(expr).(*ast.FuncLit); !lit {
		edits = append(edits, r.followedReads(start, end, forms)...)
	}
	return string(apply(r.f.src[start:end], edits)), true
}

// insert is a conversion's text inserted at an offset of the generated Go.
type insert struct {
	at, size int
	text     string
	open     bool
}

// productInserts returns the conversions that wrap each floating-point
// product of js in its own type, in the order apply needs, or the product
// whose type the generated file cannot name.
func (r *rewriter) productInserts(js transpile.JS) ([]insert, *ast.BinaryExpr) {
	var inserts []insert
	for _, p := range js.FloatProducts {
		typ, ok := r.typeName(r.pkg.Info.Types[p].Type)
		if !ok {
			return nil, p
		}
		size := int(p.End() - p.Pos())
		inserts = append(inserts, insert{r.offset(p.Pos()), size, typ + "(", true}, insert{r.offset(p.End()), size, ")", false})
	}
	// At one offset, closings come first, inner ones before outer ones, and
	// then openings, outer ones before inner ones.
	slices.SortStableFunc(inserts, func(a, b insert) int {
		if c := cmp.Compare(a.at, b.at); c != 0 {
			return c
		}
		switch {
		case a.open != b.open && !a.open:
			return -1
		case a.open != b.open:
			return 1
		case a.open:
			return cmp.Compare(b.size, a.size)
		}
		return cmp.Compare(a.size, b.size)
	})
	return inserts, nil
}

// typeName returns how the generated file names t.
func (r *rewriter) typeName(t types.Type) (string, bool) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		return t.Name(), true
	case *types.Named:
		obj := t.Obj()
		if t.TypeArgs().Len() > 0 || obj.Pkg() == nil {
			return "", false
		}
		if obj.Pkg() == r.pkg.Types {
			return obj.Name(), true
		}
		for _, imp := range r.ast.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p != obj.Pkg().Path() {
				continue
			}
			switch {
			case imp.Name == nil:
				return obj.Pkg().Name() + "." + obj.Name(), true
			case imp.Name.Name == ".":
				return obj.Name(), true
			case imp.Name.Name != "_":
				return imp.Name.Name + "." + obj.Name(), true
			}
		}
	}
	return "", false
}

// add appends a translated expression to the table and returns its
// reference. An entry is [function, [descriptors]]: the type of each
// capture.
func (r *rewriter) add(js transpile.JS) string {
	types := make([]string, len(js.Types))
	for i, t := range js.Types {
		types[i] = strconv.Quote(t)
	}
	list := strings.Join(types, ", ")
	r.types = append(r.types, "{"+list+"}")
	r.table = append(r.table, "["+js.Source+", ["+list+"]]")
	ref := r.key + "." + strconv.Itoa(len(r.table)-1)
	if r.current != nil {
		r.current.refs, r.current.js = append(r.current.refs, ref), append(r.current.js, js)
	}
	return ref
}
