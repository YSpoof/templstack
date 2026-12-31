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
// so the generator lists them from the page's parameters and the URL's
// query ($q, without "?"), as the view module's reads export (ui/view.go):
//
//	(c0, c1, $q) => {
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
// server rendered, and the analysis leaves them out. The reads of a
// component rendered at page level join by the same rules
// (componentreads.go).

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
	navChildren  = "reads %s in children, which the component renders where and as often as it chooses"
)

// handleMethods are the methods of a resource that a view may call: Get,
// a read, and those that read nothing.
var handleMethods = []string{"Get", "Pending", "Failed", "Refresh"}

// pageRead is a resource read of a page's function: the Get call and why
// only rendering finds it, a format of the resource, or "" for a read at
// page level; or a call of a component (componentreads.go), rendered where
// it stands or made as a value.
type pageRead struct {
	call            *ast.CallExpr
	why             string
	rendered, value bool
}

// readWalk finds the reads of a page's function, and the first resource
// handle it uses otherwise than by a method call (passed).
type readWalk struct {
	info   *types.Info
	reads  *[]pageRead
	passed *ast.Expr
	why    string // why only rendering finds a read here, "" at page level
	// template tells that the walk is inside the template's function.
	template bool
	// head holds the children of the calls of ui.Head (headChildren).
	head map[*ast.FuncLit]bool
}

// findReads returns the reads of the function fd, in the order its Go
// makes them, and the first resource handle it passes on whole, or nil.
func findReads(info *types.Info, fd *ast.FuncDecl) (found []pageRead, passed ast.Expr) {
	readWalk{info: info, reads: &found, passed: &passed, head: headChildren(info, fd.Body)}.walk(fd.Body)
	return found, passed
}

// headChildren returns the function literals of body that templ wrote for
// the children of a call of ui.Head: ui.Head renders its children once,
// where the call stands, so a read in them is the page's own, unlike a
// read in the children of a component (navChildren).
func headChildren(info *types.Info, body ast.Node) map[*ast.FuncLit]bool {
	children := map[types.Object]*ast.FuncLit{}
	head := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			// templ_7745c5c3_VarN := templruntime.GeneratedTemplate(func…)
			if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				break
			}
			id, _ := n.Lhs[0].(*ast.Ident)
			call, _ := n.Rhs[0].(*ast.CallExpr)
			if id == nil || call == nil || len(call.Args) != 1 {
				break
			}
			if lit, ok := call.Args[0].(*ast.FuncLit); ok && templFunc(lit) && info.Defs[id] != nil {
				children[info.Defs[id]] = lit
			}
		case *ast.CallExpr:
			// ui.Head().Render(templ.WithChildren(ctx, templ_7745c5c3_VarN), …)
			render, _ := n.Fun.(*ast.SelectorExpr)
			if render == nil || render.Sel.Name != "Render" || len(n.Args) == 0 {
				break
			}
			placed, _ := ast.Unparen(render.X).(*ast.CallExpr)
			with, _ := n.Args[0].(*ast.CallExpr)
			if placed == nil || with == nil || len(with.Args) != 2 {
				break
			}
			callee, _ := placed.Fun.(*ast.SelectorExpr)
			if callee == nil {
				break
			}
			if fn, _ := info.Uses[callee.Sel].(*types.Func); fn == nil || !isFuncOf(fn, uiPath) || fn.Name() != "Head" {
				break
			}
			if id, ok := with.Args[1].(*ast.Ident); ok {
				if lit := children[info.Uses[id]]; lit != nil {
					head[lit] = true
				}
			}
		}
		return true
	})
	return head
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
		if templFunc(n) && w.template {
			// The children of a call, which templ writes as a function
			// inside the template's: ui.Head's are rendered once, where
			// the call stands; a component's, where and as often as it
			// chooses.
			if w.head[n] {
				return w
			}
			w.within(navChildren).walk(n.Body)
			return nil
		}
		if templFunc(n) {
			w.template = true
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
		if w.component(n) {
			return nil
		}
		sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		s := w.info.Selections[sel]
		if !ok || s == nil || s.Kind() != types.MethodVal || !transpile.IsResource(s.Recv()) || !slices.Contains(handleMethods, sel.Sel.Name) {
			return w
		}
		if sel.Sel.Name == "Get" {
			*w.reads = append(*w.reads, pageRead{call: n, why: w.why})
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
	if !ok || !packageLevel(v) {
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
	a := newReadArgs(bb, fd)
	body, _, why, at := a.list(fd)
	if why != "" {
		if at != "" {
			why += " (at " + at + ")"
		}
		return "null", why
	}
	bb.lifted = a.unread
	var params []string
	for i := range paramsOf(fd) {
		params = append(params, "c"+strconv.Itoa(i))
	}
	return "(" + strings.Join(append(params, "$q"), ", ") + ") => {\n" + body + "}", ""
}

// pageDecls returns the page-level declarations of the page function fd,
// each {{ x := expr }} of its template's body outside any structure, by
// variable, but those of variables a statement assigns later (written),
// whose value only rendering gives.
func pageDecls(info *types.Info, fd *ast.FuncDecl, written map[types.Object]bool) map[types.Object]*ast.AssignStmt {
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
			if obj := info.Defs[identOf(a.Lhs[0])]; obj != nil && !written[obj] {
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
	fd     *ast.FuncDecl // the page's or the component's function
	decls  map[types.Object]*ast.AssignStmt
	params map[types.Object]bool
	needed map[types.Object]bool
	// used are the parameters the entries use, first the first resource
	// read, unread the reads of components whose results hold fields their
	// functions never read, uses the field reads of a component
	// (componentreads.go).
	used   map[types.Object]bool
	first  string
	unread []unreadRead
	uses   *fieldUse
}

// entry returns the entry [K, ARGS] of the read call, or why it is not
// known before rendering.
func (a *readArgs) entry(call *ast.CallExpr) (string, string) {
	name := readName(call)
	h := handleOf(a.bb.r.pkg.Info, ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	if h == nil {
		return "", fmt.Sprintf(navHandle, name)
	}
	k, ok := a.handleRef(h)
	if !ok {
		return "", navDefect
	}
	args := make([]string, len(call.Args)-1)
	for i, arg := range call.Args[1:] {
		var why string
		if args[i], why = a.argument(name, arg); why != "" {
			return "", why
		}
	}
	return "[" + k + ", [" + strings.Join(args, ", ") + "]]", ""
}

// argument returns the JavaScript of e, an argument of a read of name, or
// why it is not known before rendering.
func (a *readArgs) argument(name string, e ast.Expr) (string, string) {
	if why := a.check(name, e); why != "" {
		return "", why
	}
	return a.js(name, e)
}

// check returns why e, an argument of a read of name or a value it
// depends on, is not known before rendering, or "". Each variable it uses
// must be a parameter, a constant, a function, a field, or a page-level
// declaration of such a value, state only by Get; those declarations are
// marked needed.
func (a *readArgs) check(name string, e ast.Expr) (why string) {
	if e == nil {
		return "" // a handle's initial or a Leader's, a constant (valueJS)
	}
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
			if v, ok := info.Uses[n].(*types.Var); ok && a.params[v] {
				a.used[v] = true
			} else if ok && !v.IsField() {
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
// expression, or what the first render of state depends on: its initial,
// and a page signal's key and initial; nil for a handle's Use, whose
// initial is a constant of its declaration, and for a Leader, whose first
// value is false.
func (a *readArgs) value(obj types.Object) ast.Expr {
	d := a.decls[obj]
	if info := a.bb.r.pkg.Info; useType(info, d.Rhs[0]) != "" || rxCall(info, d.Rhs[0]) == "Leader" {
		return nil
	}
	if stateDecl(a.bb.r.pkg.Info, d) {
		call := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
		return call.Args[len(call.Args)-1]
	}
	return d.Rhs[0]
}

// stateDecl reports whether d declares state: State, or LiveState, which
// is State in a page, or a page signal (pagestate.go), also through a
// handle, whose first render holds its initial, or for URL state the URL's
// (stateValue).
func stateDecl(info *types.Info, d *ast.AssignStmt) bool {
	if d == nil {
		return false
	}
	call := rxCall(info, d.Rhs[0])
	return call == "State" || call == "LiveState" || slices.Contains(pageSignals, call) || useType(info, d.Rhs[0]) != ""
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
		value, why := a.valueJS(obj)
		switch {
		case !ok:
			return "", navDefect
		case why != "":
			return "", why
		case stateDecl(a.bb.r.pkg.Info, a.decls[obj]):
			b.WriteString("const " + local + " = ((v) => ({ get: () => v }))(" + a.stateValue(obj, value) + ");\n")
		default:
			b.WriteString("const " + local + " = " + value + ";\n")
		}
	}
	return b.String(), ""
}
