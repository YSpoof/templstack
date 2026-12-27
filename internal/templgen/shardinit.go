package templgen

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"time"
)

// Shards declared in init (docs/shards.md): a shard whose component
// refreshes it, or whose address a procedure's ui.Refreshes takes, is
// declared var list ui.Shard0 and set in func init, among other
// statements. A page's view reads its name and option words from that one
// assignment (declaredCall) when they are constants; an address of the
// variable handed to a Refreshable of package ui (Refreshes, Invalidate,
// cx.Refresh) is only read there, any other may assign it.

// declSite is a package whose declarations the generator reads: its full
// type information and its syntax.
type declSite struct {
	info  *types.Info
	files []*ast.File
}

// declaring returns the site of the package of v, a package variable, and
// v as that site's information names it: the file's own package, or
// another package of the module, which the loader checks again with its
// bodies (Generator.moduleSources), so its objects are its own; nil when
// the generator cannot read the package.
func (r *rewriter) declaring(v *types.Var) (declSite, *types.Var) {
	if v.Pkg() == r.pkg.Types {
		return declSite{r.pkg.Info, r.pkg.Files}, v
	}
	if r.f.declarations == nil {
		return declSite{}, nil
	}
	info, files, err := r.f.declarations(v.Pkg())
	if info == nil || err != nil {
		return declSite{}, nil
	}
	for _, f := range files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				for _, id := range spec.(*ast.ValueSpec).Names {
					if w, ok := info.Defs[id].(*types.Var); ok && id.Name == v.Name() {
						return declSite{info, files}, w
					}
				}
			}
		}
	}
	return declSite{}, nil
}

// declaredName returns the constant name that the declaration of v, a
// variable of the file's package, gives it: the first of the arguments, at
// least args, of the call of one of the functions names of package ui that
// sets it (declaredCall); false when the generator cannot read it.
func (r *rewriter) declaredName(v *types.Var, args int, names ...string) (string, bool) {
	if x := r.declaredNameExpr(v, args, names...); x != nil {
		return r.constString(x)
	}
	return "", false
}

// declaredNameExpr returns the expression of the name that declaredName
// reads, or nil.
func (r *rewriter) declaredNameExpr(v *types.Var, args int, names ...string) ast.Expr {
	if v.Pkg() != r.pkg.Types || v.Parent() != r.pkg.Types.Scope() {
		return nil
	}
	call := declSite{r.pkg.Info, r.pkg.Files}.declaredCall(v)
	if call == nil || len(call.Args) < args || !isFuncCall(r.pkg.Info, call, uiPath, names...) {
		return nil
	}
	return call.Args[0]
}

// initStatements returns the top-level statements of d when it is a func
// init: those an init runs once, in order, at the program's start.
func initStatements(d ast.Decl) map[ast.Node]bool {
	fd, ok := d.(*ast.FuncDecl)
	if !ok || fd.Recv != nil || fd.Name.Name != "init" || fd.Body == nil {
		return nil
	}
	top := map[ast.Node]bool{}
	for _, s := range fd.Body.List {
		top[s] = true
	}
	return top
}

// refreshableArgs returns the arguments, without parentheses, that call
// passes as a ui.Refreshable of a function or method of package ui: what
// it receives there it only reads.
func refreshableArgs(info *types.Info, call *ast.CallExpr) []ast.Expr {
	fn := funcOf(info, call)
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != uiPath || !ok || call.Ellipsis.IsValid() {
		return nil
	}
	params := sig.Params()
	var out []ast.Expr
	for i, a := range call.Args {
		var t types.Type
		switch {
		case sig.Variadic() && i >= params.Len()-1:
			t = params.At(params.Len() - 1).Type().(*types.Slice).Elem()
		case i < params.Len():
			t = params.At(i).Type()
		}
		if t != nil && isNamed(t, uiPath, "Refreshable") {
			out = append(out, ast.Unparen(a))
		}
	}
	return out
}

// shardOption returns the word of o, an option of a shard's declaration,
// and its milliseconds: live for a call of ui.Live, debounce or every for
// a call of ui.Debounce or ui.Every with a constant duration, rounded as
// the server rounds it, limit for one of ui.TimeLimit, its whole
// milliseconds, 0 for ui.NoLimit; "" for anything else.
func (s declSite) shardOption(o ast.Expr) (string, int64) {
	opt, _ := ast.Unparen(o).(*ast.CallExpr)
	switch {
	case opt == nil:
		return "", 0
	case isFuncCall(s.info, opt, uiPath, "Live"):
		return "live", 0
	case !isFuncCall(s.info, opt, uiPath, "Debounce", "Every", "TimeLimit") || len(opt.Args) != 1:
		return "", 0
	}
	d := s.info.Types[opt.Args[0]].Value
	if d == nil {
		return "", 0
	}
	ns, exact := constant.Int64Val(constant.ToInt(d))
	switch name := funcOf(s.info, opt).Name(); {
	case !exact:
		return "", 0
	case name != "TimeLimit":
		return strings.ToLower(name), time.Duration(ns).Round(time.Millisecond).Milliseconds()
	case ns == -1: // ui.NoLimit
		return "limit", 0
	case ns < int64(time.Millisecond):
		return "", 0 // out of range: ui panics at the declaration
	}
	return "limit", time.Duration(ns).Milliseconds()
}
