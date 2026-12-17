package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Declarations, component calls and rows of a block's body (blockjs.go).

// declaration writes {{ x := expr }} or {{ x := State(ctx, v) }}.
func (bb *blockBuilder) declaration(n *parser.GoCode) {
	a, ok := bb.r.goStatement(n).(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		bb.fail(n.Expression.Range.From, stopStatement)
		return
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	obj := bb.r.pkg.Info.Defs[id]
	if obj == nil {
		bb.fail(n.Expression.Range.From, stopStatement)
		return
	}
	switch name := rxCall(bb.r.pkg.Info, a.Rhs[0]); name {
	case "":
		bb.allow("declaration")
		value, _ := bb.js(a.Rhs[0], true)
		bb.line("const " + bb.local(obj) + " = " + value + ";")
	case "State", "LiveState":
		if bb.c.shard {
			bb.fail(n.Expression.Range.From, stopShardState)
			return
		}
		if bb.page && bb.component == "" && bb.depth == 0 {
			bb.allow("pageState")
		} else {
			bb.allow("state")
		}
		call := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		initial, _ := bb.js(call.Args[1], true)
		typ := strings.TrimPrefix(transpile.Descriptor(bb.r.pkg.Info.TypeOf(call)), "s")
		bb.line("const " + bb.local(obj) + " = b.state(" + transpile.Quote(typ) + ", " + initial + ");")
	case "Derived":
		bb.fail(n.Expression.Range.From, stopDerived)
	case "Ref":
		bb.fail(n.Expression.Range.From, stopRef)
	default:
		bb.fail(n.Expression.Range.From, fmt.Sprintf(stopDeclared, name))
	}
}

// goStatement returns the statement templ copied from the {{ }} of n.
func (r *rewriter) goStatement(n *parser.GoCode) ast.Stmt {
	pos, ok := r.target(n.Expression)
	start, _, spanned := tokenSpan(n.Expression.Value)
	if !ok || !spanned {
		return nil
	}
	pos += token.Pos(start)
	var found ast.Stmt
	ast.Inspect(r.ast, func(x ast.Node) bool {
		if found != nil || x == nil || x.End() <= pos || x.Pos() > pos {
			return false
		}
		if s, ok := x.(ast.Stmt); ok && x.Pos() == pos {
			found = s
		}
		return true
	})
	return found
}

// call writes @component(args) or a marker written as @Text(...) or
// @Effect(...).
func (bb *blockBuilder) call(n *parser.TemplElementExpression) {
	at := n.Expression.Range.From
	name, _, _ := strings.Cut(strings.TrimSpace(n.Expression.Value), "(")
	if len(n.Children) > 0 {
		bb.fail(at, fmt.Sprintf(stopChildren, name))
		return
	}
	call, _ := ast.Unparen(bb.expr(n.Expression)).(*ast.CallExpr)
	if call == nil {
		bb.fail(at, stopComponent)
		return
	}
	if m := bb.r.nested[call]; m != nil {
		bb.marker("", m, call, at)
		return
	}
	fun, lbrack, _ := genericFun(call.Fun)
	info := bb.r.pkg.Info
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		if s := info.Selections[f]; s != nil {
			switch {
			case isNamed(s.Recv(), uiPath, "Shard0", "Shard1", "Shard2", "Shard3"):
				bb.fail(at, stopShard)
			case isNamed(s.Recv(), uiPath, "Form"):
				bb.fail(at, stopFormSpread)
			default:
				bb.fail(at, stopComponent)
			}
			return
		}
		if fn, ok := info.Uses[f.Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == uiPath {
			switch fn.Name() {
			case "Fail", "Redirect", "Moved", "NotFound":
				bb.fail(at, fmt.Sprintf(stopDecision, fn.Name()))
			default:
				bb.fail(at, stopHead)
			}
			return
		}
		bb.fail(at, fmt.Sprintf(stopForeign, name))
	case *ast.Ident:
		fn, ok := info.Uses[f].(*types.Func)
		switch {
		case !ok:
			bb.fail(at, stopComponent)
		case lbrack.IsValid() || fn.Signature().TypeParams().Len() > 0:
			bb.fail(at, fmt.Sprintf(stopGeneric, name))
		default:
			bb.callComponent(f.Name, call, at)
		}
	default:
		bb.fail(at, stopComponent)
	}
}

// callComponent writes the call of the component name of the file.
func (bb *blockBuilder) callComponent(name string, call *ast.CallExpr, at parser.Position) {
	h := bb.r.template(name)
	switch {
	case h == nil:
		bb.fail(at, fmt.Sprintf(stopOtherFile, name))
		return
	case name == bb.component || slices.Contains(bb.calls, name):
		bb.fail(at, fmt.Sprintf(stopRecursive, name))
		return
	case !bb.page && bb.r.hasCandidate(h.Children):
		// A page's view writes the component's blocks by reference.
		bb.fail(at, fmt.Sprintf(stopNested, name))
		return
	case bb.c.shard && bb.r.declaresState(h.Children):
		// Checked at every call: the component's function may have been
		// built for a block outside a shard.
		bb.fail(at, stopShardState)
		return
	}
	bb.allow("component")
	ref := bb.componentRef(name, h, at)
	args := []string{ref}
	for _, a := range call.Args {
		v, _ := bb.js(a, true)
		args = append(args, v)
	}
	bb.write("b.component(" + strings.Join(args, ", ") + ")")
}

// componentRef returns the JavaScript of the reference of the function of
// component name, whose template is h, building it first if needed.
func (bb *blockBuilder) componentRef(name string, h *parser.HTMLTemplate, at parser.Position) string {
	return bb.componentFunc(name, h, at, func(cb *blockBuilder) string {
		cb.state = bb.r.declaresState(h.Children)
		cb.nodes(h.Children, nil, true)
		cb.flush()
		return "{\nlet o = \"\";\n" + cb.out.String() + "return o;\n}"
	})
}

// componentKeyRef returns the JavaScript of the reference of the function
// that gives the text of key, the key attribute of the element component
// name starts with, for the component's arguments.
func (bb *blockBuilder) componentKeyRef(name string, h *parser.HTMLTemplate, key parser.Attribute, at parser.Position) string {
	return bb.componentFunc(name+"#key", h, at, func(cb *blockBuilder) string { return "(" + cb.keyText(key) + ")" })
}

// componentFunc returns the JavaScript of the reference of the table entry
// fn, a function of the component whose template is h, with the
// component's parameters: () => (b, p0, ...) => BODY, where body gives BODY.
// It builds it once per block, and once per file when the block builds.
func (bb *blockBuilder) componentFunc(fn string, h *parser.HTMLTemplate, at parser.Position, body func(cb *blockBuilder) string) string {
	bb.called[templateName(h)] = true
	if ref, ok := bb.r.components[fn]; ok {
		return transpile.Quote(ref)
	}
	if _, ok := (*bb.built)[fn]; ok {
		return placeholder(fn)
	}
	name := templateName(h)
	fd := bb.r.templateDecl(h)
	if fd == nil {
		bb.fail(at, fmt.Sprintf(stopOtherFile, name))
		return ""
	}
	cb := &blockBuilder{r: bb.r, c: bb.c, start: fd.Pos(), end: fd.End(), locals: map[types.Object]string{}, used: map[string]bool{},
		byKey: map[captureKey]int{}, component: name, calls: append(append([]string{}, bb.calls...), bb.component), built: bb.built, called: bb.called, page: bb.page, notes: bb.notes}
	params := []string{"b"}
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			if obj := bb.r.pkg.Info.Defs[id]; obj != nil {
				params = append(params, cb.local(obj))
			}
		}
	}
	source := body(cb)
	switch {
	case cb.stop != nil:
		bb.stop = cb.stop
		return ""
	case len(cb.products) > 0:
		// The conversions would change the component's Go for every caller.
		bb.fail(at, fmt.Sprintf(stopFloatComponent, name))
		return ""
	}
	bb.warns = append(bb.warns, cb.warns...)
	(*bb.built)[fn] = &builtComponent{order: len(*bb.built), source: "() => (" + strings.Join(params, ", ") + ") => " + source}
	return placeholder(fn)
}

// rowKey returns a function that gives the JavaScript of the key of a row
// of body: the key attribute of the element the row starts with, or of the
// element the component the row calls starts with; nil when the row has no
// key. It is called inside the row, where its variables are declared.
func (bb *blockBuilder) rowKey(body []parser.Node) func() string {
	if key := rowKeyAttr(rowElement(body)); key != nil {
		return func() string { return bb.keyText(key) }
	}
	call, ok := rowNode(body).(*parser.TemplElementExpression)
	if !ok || len(call.Children) > 0 {
		return nil
	}
	h := bb.r.calledTemplate(call)
	if h == nil {
		return nil
	}
	key := rowKeyAttr(rowElement(h.Children))
	if key == nil {
		return nil
	}
	return func() string {
		at := call.Expression.Range.From
		args := []string{bb.componentKeyRef(templateName(h), h, key, at)}
		// callComponent wraps the arguments' products in the Go already.
		for _, a := range ast.Unparen(bb.expr(call.Expression)).(*ast.CallExpr).Args {
			v, _ := bb.js(a, false)
			args = append(args, v)
		}
		return "b.component(" + strings.Join(args, ", ") + ")"
	}
}

// template returns the template of the file named name, or nil.
func (r *rewriter) template(name string) *parser.HTMLTemplate {
	for _, n := range r.f.t.Nodes {
		if t, ok := n.(*parser.HTMLTemplate); ok && templateName(t) == name {
			return t
		}
	}
	return nil
}

// calledTemplate returns the template of the file that n calls, or nil for
// a marker or anything else.
func (r *rewriter) calledTemplate(n *parser.TemplElementExpression) *parser.HTMLTemplate {
	call, _ := ast.Unparen(r.goExprAt(n.Expression)).(*ast.CallExpr)
	if call == nil || r.nested[call] != nil {
		return nil
	}
	fun, _, _ := genericFun(call.Fun)
	if id, ok := fun.(*ast.Ident); ok {
		return r.template(id.Name)
	}
	return nil
}

// anyNode reports whether match holds for a node among nodes or below; with
// follow, also in the templates of the file's components they call, each
// entered once.
func (r *rewriter) anyNode(nodes []parser.Node, follow bool, match func(parser.Node) bool) bool {
	found := false
	entered := map[*parser.HTMLTemplate]bool{}
	var walk func(nodes []parser.Node, _ parser.Node, _ bool)
	walk = func(nodes []parser.Node, _ parser.Node, _ bool) {
		for _, n := range nodes {
			if found = found || match(n); found {
				return
			}
			if call, ok := n.(*parser.TemplElementExpression); ok && follow {
				if h := r.calledTemplate(call); h != nil && !entered[h] {
					entered[h] = true
					walk(h.Children, nil, true)
				}
			}
			forBodies(n, nil, walk)
		}
	}
	walk(nodes, nil, true)
	return found
}

// hasCandidate reports whether a candidate for a block stands among nodes or
// below.
func (r *rewriter) hasCandidate(nodes []parser.Node) bool {
	return r.anyNode(nodes, false, func(n parser.Node) bool { return r.f.candidates[n] != nil })
}

// declaresState reports whether {{ x := State(ctx, v) }} stands among nodes
// or below, also in the components they call.
func (r *rewriter) declaresState(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(n parser.Node) bool {
		gc, ok := n.(*parser.GoCode)
		if !ok {
			return false
		}
		a, ok := r.goStatement(gc).(*ast.AssignStmt)
		return ok && len(a.Rhs) == 1 && isStateCall(rxCall(r.pkg.Info, a.Rhs[0]))
	})
}

// rowNode returns the node a row of a for loop starts with after its
// declarations and Go comments, which write nothing, or nil.
func rowNode(body []parser.Node) parser.Node {
	for _, n := range stripEnds(body) {
		switch n.(type) {
		case *parser.GoCode, *parser.GoComment:
			continue
		}
		return n
	}
	return nil
}

// rowElement returns the element a row of a for loop starts with, or nil.
func rowElement(body []parser.Node) *parser.Element {
	el, _ := rowNode(body).(*parser.Element)
	return el
}

// rowKeyAttr returns the attribute that keys row (browser/keep.js keyOf):
// data-templstack-key, else id; nil when it has neither.
func rowKeyAttr(row *parser.Element) parser.Attribute {
	if row == nil {
		return nil
	}
	for _, name := range []string{"data-templstack-key", "id"} {
		for _, a := range row.Attributes {
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				if strings.EqualFold(a.Key.String(), name) {
					return a
				}
			case *parser.ExpressionAttribute:
				if strings.EqualFold(a.Key.String(), name) {
					return a
				}
			}
		}
	}
	return nil
}

// keyText returns the JavaScript of the text of the key attribute a of a
// row.
func (bb *blockBuilder) keyText(a parser.Attribute) string {
	if c, ok := a.(*parser.ConstantAttribute); ok {
		return transpile.Quote(c.Value)
	}
	e := a.(*parser.ExpressionAttribute).Expression
	expr := bb.expr(e)
	value, _ := bb.js(expr, false)
	return bb.text(e, expr, value)
}

// focusable reports whether the row holds a form field, a button or a
// two-way binding, whose typed text or focus a match by position may move.
func (r *rewriter) focusable(row parser.Node) bool {
	return r.anyNode([]parser.Node{row}, false, func(n parser.Node) bool {
		el, ok := n.(*parser.Element)
		if !ok {
			return false
		}
		switch strings.ToLower(el.Name) {
		case "input", "select", "textarea", "button":
			return true
		}
		for _, a := range el.Attributes {
			if s, ok := a.(*parser.SpreadAttributes); ok {
				call, _ := ast.Unparen(r.goExprAt(s.Expression)).(*ast.CallExpr)
				if m := r.nested[call]; m != nil && m.m.kind == bindKind {
					return true
				}
			}
		}
		return false
	})
}

// productEdits returns the edits that wrap each floating-point product of
// js in a conversion to its own type in the generated Go (value.go
// wrapped), or false when a type cannot be named there.
func (r *rewriter) productEdits(js transpile.JS) ([]edit, bool) {
	inserts, bad := r.productInserts(js)
	edits := make([]edit, len(inserts))
	for i, in := range inserts {
		edits[i] = edit{in.at, in.at, in.text}
	}
	return edits, bad == nil
}
