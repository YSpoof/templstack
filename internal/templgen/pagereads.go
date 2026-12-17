package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// Reads known before rendering: a page whose view navigates in the browser
// sends the reads of its first render with the navigation's one request,
// so the generator lists them from the page's parameters alone, as the
// view module's reads export (ui/view.go):
//
//	(c0, c1) => {
//	const v_next = ((id) => $.add(id, 1n))(c0);
//	return [[2, [c0, c1]], [2, [v_next, null]]];
//	}
//
// Each entry is [K, ARGS]: K the view's capture of the resource read, ARGS
// the read's arguments after ctx as raw values, written by the emitter of
// the view's own expressions (apply), which the browser encodes as a
// resource request's arguments (encodeArgument). The entries follow render
// order and may repeat a set.
//
// A read is listed when the page's function makes it at page level: in a
// {{ }} declaration, a text, an attribute, a component's argument (an
// Effect's value included) or the header of an if, a for or a switch (a
// block's included), not in their bodies, in a function literal or in the
// second operand of && or ||; and when its arguments use only the page's
// parameters, constants, functions, page-level declarations whose values
// are such, and page-level state read by Get, which a first render holds
// at its initial (State, and LiveState, which is State in a page), whose
// initial is such a value too. A view with any other read, or a resource
// handle used otherwise than by a call of Get, Pending, Failed or Refresh,
// keeps its view for the development check and navigates through the
// server: its reads are null. The function literals handed to a function
// of package on (handlers, triggers) or to Effect run once the page is
// bound, never while rendering: their reads fetch then, as on a page the
// server rendered, and the analysis leaves them out.

// The reasons a page with a view navigates through the server, as
// -explain writes them after "server navigation: ".
const (
	navBranch    = "reads %s in a branch"
	navRow       = "reads %s in a row"
	navFunction  = "reads %s in a function literal, which rendering may call"
	navOperand   = "reads %s in the second operand of && or ||, which may not run"
	navHandle    = "passes %s on whole: a component or a function may read it while rendering"
	navDependent = "reads %s with an argument that depends on the read of %s"
	navUnknown   = "reads %s with an argument that depends on %s, which only rendering gives"
	navState     = "reads %s with an argument that uses state %s otherwise than by Get"
	navArgument  = "reads %s with an argument the browser cannot compute: %v"
	navDefect    = "the reads of the view could not be written (a defect: please report)"
)

// handleMethods are the methods of a resource that a view may call: Get,
// a read, and those that read nothing.
var handleMethods = []string{"Get", "Pending", "Failed", "Refresh"}

// pageRead is a resource read of a page's function: the Get call and why
// only rendering finds it, a format of the resource, or "" for a read at
// page level.
type pageRead struct {
	call *ast.CallExpr
	why  string
}

// readWalk finds the reads of a page's function, and the first resource
// handle it uses otherwise than by a method call (passed).
type readWalk struct {
	info   *types.Info
	reads  *[]pageRead
	passed *ast.Expr
	why    string // why only rendering finds a read here, "" at page level
}

// within returns w for a part of the function that only some renders run;
// the outermost reason counts, but a function literal's (Visit).
func (w readWalk) within(why string) readWalk {
	if w.why == "" {
		w.why = why
	}
	return w
}

// walk walks the nodes that are not nil with w.
func (w readWalk) walk(nodes ...ast.Node) {
	for _, n := range nodes {
		if n != nil {
			ast.Walk(w, n)
		}
	}
}

func (w readWalk) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.IfStmt:
		w.walk(n.Init, n.Cond)
		w.within(navBranch).walk(n.Body, n.Else)
	case *ast.SwitchStmt:
		w.walk(n.Init, n.Tag)
		w.within(navBranch).walk(n.Body)
	case *ast.TypeSwitchStmt:
		w.walk(n.Init, n.Assign)
		w.within(navBranch).walk(n.Body)
	case *ast.SelectStmt:
		w.within(navBranch).walk(n.Body)
	case *ast.ForStmt:
		w.walk(n.Init, n.Cond)
		w.within(navRow).walk(n.Post, n.Body)
	case *ast.RangeStmt:
		w.walk(n.X)
		w.within(navRow).walk(n.Body)
	case *ast.FuncLit:
		if templFunc(n) {
			return w
		}
		w.why = navFunction // named so also in a row or a branch
		w.walk(n.Body)
	case *ast.BinaryExpr:
		if n.Op != token.LAND && n.Op != token.LOR {
			return w
		}
		w.walk(n.X)
		w.within(navOperand).walk(n.Y)
	case *ast.CallExpr:
		if boundLater(w.info, n) {
			w.walk(n.Fun)
			for _, arg := range n.Args {
				if _, lit := ast.Unparen(arg).(*ast.FuncLit); !lit {
					w.walk(arg)
				}
			}
			return nil
		}
		sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		s := w.info.Selections[sel]
		if !ok || s == nil || s.Kind() != types.MethodVal || !transpile.IsResource(s.Recv()) || !slices.Contains(handleMethods, sel.Sel.Name) {
			return w
		}
		if sel.Sel.Name == "Get" {
			*w.reads = append(*w.reads, pageRead{n, w.why})
		}
		if handleOf(w.info, sel.X) == nil {
			w.walk(sel.X) // a handle an expression gives is passed on
		}
		for _, arg := range n.Args {
			w.walk(arg)
		}
	case ast.Expr:
		if tv, ok := w.info.Types[n]; ok && tv.IsValue() && transpile.IsResource(tv.Type) && *w.passed == nil {
			*w.passed = n
		}
		return w
	default:
		return w
	}
	return nil
}

// boundLater reports whether call is of a function of package on (a
// handler, a trigger) or of Effect, whose function literal arguments run
// once the page is bound, not while rendering.
func boundLater(info *types.Info, call *ast.CallExpr) bool {
	id, _, _ := callee(nil, nil, call.Fun)
	fn, ok := info.Uses[id].(*types.Func)
	return ok && fn.Pkg() != nil && (fn.Pkg().Path() == onPath || fn.Pkg().Path() == rxPath && fn.Name() == "Effect")
}

// templFunc reports whether lit is the function templ writes around a
// template's body: its parameters, at least one, named by templ.
func templFunc(lit *ast.FuncLit) bool {
	params := lit.Type.Params.List
	return len(params) > 0 && !slices.ContainsFunc(params, func(f *ast.Field) bool {
		return slices.ContainsFunc(f.Names, func(id *ast.Ident) bool { return !strings.HasPrefix(id.Name, "templ_7745c5c3_") })
	})
}

// handleOf returns the package variable of the resource handle e names,
// written x or pkg.x, or nil.
func handleOf(info *types.Info, e ast.Expr) *types.Var {
	id := identOf(e)
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		if _, pkg := info.Uses[identOf(sel.X)].(*types.PkgName); pkg {
			id = sel.Sel
		}
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg().Scope().Lookup(v.Name()) != v {
		return nil
	}
	return v
}

func identOf(e ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(e).(*ast.Ident)
	return id
}

// readName returns the resource a Get call reads, as written.
func readName(call *ast.CallExpr) string {
	return types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
}

// pageReads returns the reads function of the view bb built of the page
// function fd, or "null" and why the page navigates through the server,
// with its place. It runs after the view is written, whose captures and
// locals it uses.
func (bb *blockBuilder) pageReads(fd *ast.FuncDecl) (reads, why string) {
	info := bb.r.pkg.Info
	var found []pageRead
	var passed ast.Expr
	readWalk{info: info, reads: &found, passed: &passed}.walk(fd.Body)
	at := token.NoPos
	if passed != nil {
		at, why = passed.Pos(), fmt.Sprintf(navHandle, types.ExprString(passed))
	}
	for _, read := range found {
		if read.why != "" && (at == token.NoPos || read.call.Pos() < at) {
			at, why = read.call.Pos(), fmt.Sprintf(read.why, readName(read.call))
		}
	}
	if why != "" {
		return "null", why + " (at " + bb.r.where(at) + ")"
	}
	a := &readArgs{bb: bb, decls: pageDecls(info, fd), params: map[types.Object]bool{}, needed: map[types.Object]bool{}}
	var params []string
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			a.params[info.Defs[id]] = true
			params = append(params, "c"+strconv.Itoa(len(params)))
		}
	}
	entries := make([]string, len(found))
	for i, read := range found {
		if entries[i], why = a.entry(read.call); why != "" {
			return "null", why + " (at " + bb.r.where(read.call.Pos()) + ")"
		}
	}
	lines, why := a.locals()
	if why != "" {
		return "null", why
	}
	return "(" + strings.Join(params, ", ") + ") => {\n" + lines + "return [" + strings.Join(entries, ", ") + "];\n}", ""
}

// pageDecls returns the page-level declarations of the page function fd,
// each {{ x := expr }} of its template's body outside any structure, by
// variable.
func pageDecls(info *types.Info, fd *ast.FuncDecl) map[types.Object]*ast.AssignStmt {
	decls := map[types.Object]*ast.AssignStmt{}
	var body *ast.BlockStmt
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok && body == nil && templFunc(lit) {
			body = lit.Body
		}
		return body == nil
	})
	if body == nil {
		return decls
	}
	for _, s := range body.List {
		if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if obj := info.Defs[identOf(a.Lhs[0])]; obj != nil {
				decls[obj] = a
			}
		}
	}
	return decls
}

// readArgs writes the entries of a page's reads and the page-level
// declarations their arguments need.
type readArgs struct {
	bb     *blockBuilder
	decls  map[types.Object]*ast.AssignStmt
	params map[types.Object]bool
	needed map[types.Object]bool
}

// entry returns the entry [K, ARGS] of the read call, or why it is not
// known before rendering.
func (a *readArgs) entry(call *ast.CallExpr) (string, string) {
	name := readName(call)
	h := handleOf(a.bb.r.pkg.Info, ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	if h == nil {
		return "", fmt.Sprintf(navHandle, name)
	}
	k, ok := a.bb.byKey[captureKey{h, ""}]
	if !ok {
		return "", navDefect
	}
	args := make([]string, len(call.Args)-1)
	for i, arg := range call.Args[1:] {
		if why := a.check(name, arg); why != "" {
			return "", why
		}
		var why string
		if args[i], why = a.js(name, arg); why != "" {
			return "", why
		}
	}
	return "[" + strconv.Itoa(k) + ", [" + strings.Join(args, ", ") + "]]", ""
}

// check returns why e, an argument of a read of name or a value it
// depends on, is not known before rendering, or "". Each variable it uses
// must be a parameter, a constant, a function, a field, or a page-level
// declaration of such a value, state only by Get; those declarations are
// marked needed.
func (a *readArgs) check(name string, e ast.Expr) (why string) {
	info := a.bb.r.pkg.Info
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if resourceGet(info, n) {
				why = fmt.Sprintf(navDependent, name, readName(n))
			} else if obj := a.stateGet(n); obj != nil {
				why = a.local(name, obj)
				return false
			}
		case *ast.Ident:
			if v, ok := info.Uses[n].(*types.Var); ok && !v.IsField() && !a.params[v] {
				switch d := a.decls[v]; {
				case d == nil:
					why = fmt.Sprintf(navUnknown, name, n.Name)
				case stateDecl(info, d):
					why = fmt.Sprintf(navState, name, n.Name)
				default:
					why = a.local(name, v)
				}
			}
		}
		return why == ""
	})
	return why
}

// stateGet returns the page-level state that call reads by Get, or nil.
func (a *readArgs) stateGet(call *ast.CallExpr) types.Object {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Get" || len(call.Args) > 0 {
		return nil
	}
	obj := a.bb.r.pkg.Info.Uses[identOf(sel.X)]
	if !stateDecl(a.bb.r.pkg.Info, a.decls[obj]) {
		return nil
	}
	return obj
}

// local marks the page-level declaration of obj needed and returns why its
// value, the expression of a plain declaration or the initial of state, is
// not known before rendering, or "".
func (a *readArgs) local(name string, obj types.Object) string {
	if a.needed[obj] {
		return ""
	}
	a.needed[obj] = true
	return a.check(name, a.value(obj))
}

// value returns the value of the page-level declaration of obj: its
// expression, or the initial of state.
func (a *readArgs) value(obj types.Object) ast.Expr {
	d := a.decls[obj]
	if stateDecl(a.bb.r.pkg.Info, d) {
		return ast.Unparen(d.Rhs[0]).(*ast.CallExpr).Args[1]
	}
	return d.Rhs[0]
}

// stateDecl reports whether d declares state: State, or LiveState, which
// is State in a page.
func stateDecl(info *types.Info, d *ast.AssignStmt) bool {
	if d == nil {
		return false
	}
	call := rxCall(info, d.Rhs[0])
	return call == "State" || call == "LiveState"
}

// js returns the JavaScript of e, a value a read of name depends on,
// written as the view writes its expressions, or why the browser cannot
// compute it.
func (a *readArgs) js(name string, e ast.Expr) (string, string) {
	bb := a.bb
	js, err := transpile.Expr(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, e, transpile.Sources(bb.r.f.sources))
	if err != nil {
		return "", fmt.Sprintf(navArgument, name, errorsOf(err)[0])
	}
	captures := len(bb.captures)
	out := bb.apply(js, e.Pos())
	if len(bb.captures) != captures || bb.stop != nil {
		return "", navDefect // check let through what the view did not capture
	}
	return out, ""
}

// locals returns the declarations of the needed page-level variables in
// source order, under the view's names: a plain one as the view writes
// it, state as an object whose get gives its initial.
func (a *readArgs) locals() (string, string) {
	objs := slices.SortedFunc(maps.Keys(a.needed), func(x, y types.Object) int { return cmp.Compare(x.Pos(), y.Pos()) })
	var b strings.Builder
	for _, obj := range objs {
		local, ok := a.bb.locals[obj]
		value, why := a.js(obj.Name(), a.value(obj))
		switch {
		case !ok:
			return "", navDefect
		case why != "":
			return "", why
		case stateDecl(a.bb.r.pkg.Info, a.decls[obj]):
			b.WriteString("const " + local + " = ((v) => ({ get: () => v }))(" + value + ");\n")
		default:
			b.WriteString("const " + local + " = " + value + ";\n")
		}
	}
	return b.String(), ""
}
