package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Children and component values in a block or a page's view (blockjs.go).
// A component value is a builder function, (b) => string, run with the
// builder of whoever renders it, as templ's Go runs a templ.Component with
// the ctx of whoever renders it:
//
//   - the children of a call, (b) => { let o = ""; ...; return o; }, built
//     by the caller's builder: its locals, captures and markers, as templ
//     writes the children's closure inside the caller's function. The
//     callee's form takes them as its last parameter, ch, when its tree
//     writes { children... }, which is o += ch(b). Children of a callee
//     whose tree never writes them are not built: templ never runs their
//     closure, so they show nothing and stop nothing.
//   - a call of a template of the module made as a value, its arguments
//     evaluated where the value is made, as Go evaluates them:
//     ((a0) => (b) => b.component(REF, a0))(ARG0);
//   - templ.NopComponent, (b) => "";
//   - a parameter or a local of the template that holds one of these.
//
// @v writes o += v(b).

// The phrases of the component values that stop a block, as its warning
// names them after "its body".
const (
	stopComponentOutside = "passes %s, a templ.Component from outside the block or the view: make the component value inside it"
	stopComponentGo      = "renders %s, a component written in Go: make it a template, or place it through a shard"
	stopGetChildren      = "calls templ.GetChildren: write { children... } where the children go"
	stopComponentField   = "renders %s, a templ.Component in a field of a struct, which the browser cannot hold: pass the component as the children of the call, or as an argument of its own"
)

// noChildren is the children of a call without any, templ.NopComponent's
// builder function.
const noChildren = `(b) => ""`

// rendersChildren reports whether { children... } stands among nodes or
// below, in children of the calls among them too, as templ's generator
// reads a template's children (containsChildrenExpression).
func (r *rewriter) rendersChildren(nodes []parser.Node) bool {
	return r.anyNode(nodes, false, func(_ *rewriter, n parser.Node) bool {
		_, ok := n.(*parser.ChildrenExpression)
		return ok
	})
}

// childrenExpr writes { children... }: the children of the component being
// built, its parameter ch. A block or a page's own { children... } stops:
// the children of the template around it are a templ.Component of the
// server's.
func (bb *blockBuilder) childrenExpr(n *parser.ChildrenExpression) {
	if bb.form == nil {
		bb.fail(n.Range.From, stopChildrenExpr)
		return
	}
	bb.allow("children")
	bb.scoped(bb.scope("c"), func() { bb.write("ch(b)") })
}

// writeChildrenCall writes the call b.component(args..., CHILDREN) of a
// component whose form takes children: the children's function, built
// here with the caller's builder, or noChildren. The children of a varied
// call (varied) take back b.vary while they render, as the server's do
// (varyEdits).
func (bb *blockBuilder) writeChildrenCall(args []string, children []parser.Node, varied bool) {
	bb.allow("children")
	if len(children) == 0 {
		bb.write("b.component(" + strings.Join(append(args, noChildren), ", ") + ")")
		return
	}
	bb.writeWith("b.component("+strings.Join(args, ", ")+", ", func() {
		if varied {
			bb.line("b.vary(-1);")
		}
		bb.nodes(children, nil, false)
		if varied {
			bb.line("b.vary(1);")
		}
	})
}

// writeWith writes o += HEAD(b) => { let o = ""; ...; return o; });, the
// call that head starts, whose last argument is a builder function: body
// writes it with the caller's builder.
func (bb *blockBuilder) writeWith(head string, body func()) {
	bb.line("o += " + head + "(b) => {")
	bb.depth++
	bb.line(`let o = "";`)
	bb.inner++
	bb.lazily(body) // children and a fallback run as often as their callee writes them
	bb.inner--
	bb.line("return o;")
	bb.depth--
	bb.line("});")
}

// skipChildren records the children's closure of call, whose callee never
// renders them: what it reads is never shown (fieldUses).
func (bb *blockBuilder) skipChildren(call *ast.CallExpr, children []parser.Node) {
	if len(children) == 0 {
		return
	}
	if lit := bb.r.childrenLit(call); lit != nil {
		if bb.r.unrendered == nil {
			bb.r.unrendered = map[ast.Node]bool{}
		}
		bb.r.unrendered[lit] = true
	}
}

// childrenLit returns the function templ writes for the children of call,
// a component call it renders as call.Render(templ.WithChildren(ctx, v),
// ...) after v := templruntime.GeneratedTemplate(func ...), or nil.
func (r *rewriter) childrenLit(call *ast.CallExpr) *ast.FuncLit {
	info := r.pkg.Info
	var v types.Object
	ast.Inspect(r.ast, func(n ast.Node) bool {
		render, ok := n.(*ast.CallExpr)
		if !ok || v != nil {
			return v == nil
		}
		sel, ok := render.Fun.(*ast.SelectorExpr)
		if !ok || sel.X != ast.Expr(call) || sel.Sel.Name != "Render" || len(render.Args) == 0 {
			return true
		}
		if with, ok := render.Args[0].(*ast.CallExpr); ok && len(with.Args) == 2 {
			v = info.Uses[identOf(with.Args[1])]
		}
		return false
	})
	var lit *ast.FuncLit
	ast.Inspect(r.ast, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if ok && v != nil && len(a.Lhs) == 1 && len(a.Rhs) == 1 && info.Defs[identOf(a.Lhs[0])] == v {
			if c, ok := a.Rhs[0].(*ast.CallExpr); ok && len(c.Args) == 1 {
				lit, _ = c.Args[0].(*ast.FuncLit)
			}
		}
		return lit == nil
	})
	return lit
}

// templateCall reports whether call calls a function of the module by its
// name, which callee resolves: not a method, a marker, a function of ui, or
// a value.
func (r *rewriter) templateCall(call *ast.CallExpr) bool {
	if call == nil || r.nested[call] != nil {
		return false
	}
	fn := funcOf(r.pkg.Info, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() != uiPath && fn.Signature().Recv() == nil
}

// isComponent reports whether a value of type t is a templ.Component: the
// interface itself, templ.ComponentFunc, any type with its Render method.
func (r *rewriter) isComponent(t types.Type) bool {
	if t == nil {
		return false
	}
	for _, p := range r.pkg.Types.Imports() {
		if p.Path() == templPath {
			iface, _ := p.Scope().Lookup("Component").Type().Underlying().(*types.Interface)
			return iface != nil && types.Implements(t, iface)
		}
	}
	return false
}

// componentValue returns the JavaScript of e, a templ.Component, as a
// builder function, or stops the builder.
func (bb *blockBuilder) componentValue(e ast.Expr) string {
	info := bb.r.pkg.Info
	text := types.ExprString(e)
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if name, ok := bb.locals[info.Uses[x]]; ok {
			bb.allow("componentValue")
			return name
		}
		if _, ok := info.Uses[x].(*types.Var); ok {
			bb.failGo(e.Pos(), fmt.Sprintf(stopComponentOutside, text))
			return "undefined"
		}
	case *ast.SelectorExpr:
		if v, ok := info.Uses[x.Sel].(*types.Var); ok && v.Pkg() != nil && v.Pkg().Path() == templPath && v.Name() == "NopComponent" {
			bb.allow("componentValue")
			return "(" + noChildren + ")"
		}
		if s := info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
			if js, ok := bb.fieldComponent(x); ok {
				return js // structargs.go
			}
			bb.failGo(e.Pos(), fmt.Sprintf(stopComponentField, text))
			return "undefined"
		}
		if _, ok := info.Uses[x.Sel].(*types.Var); ok {
			bb.failGo(e.Pos(), fmt.Sprintf(stopComponentOutside, text))
			return "undefined"
		}
	case *ast.CallExpr:
		if bb.r.templateCall(x) {
			return bb.componentCallValue(x)
		}
	}
	bb.failGo(e.Pos(), fmt.Sprintf(stopComponentGo, text))
	return "undefined"
}

// componentCallValue returns the JavaScript of call, a call of a template
// made as a value: its arguments evaluated now, its render where the value
// is rendered, without children (the template around it cleared them).
func (bb *blockBuilder) componentCallValue(call *ast.CallExpr) string {
	name, _, _ := strings.Cut(types.ExprString(call.Fun), "[")
	ref, takes, ok := bb.callee(call, name, bb.r.templatePos(call.Pos()))
	if !ok {
		return "undefined"
	}
	bb.allow("componentValue")
	params := make([]string, len(call.Args))
	args := make([]string, len(call.Args))
	for i, a := range call.Args {
		if param := bb.r.paramType(call, i); isAttributes(param) && bb.carries(a) {
			// The browser would write the marker where the value is made,
			// the server where it renders.
			bb.failGo(a.Pos(), fmt.Sprintf(stopAttrsMade, name))
			return "undefined"
		}
		params[i], args[i] = "a"+strconv.Itoa(i), bb.argument(a, bb.r.paramType(call, i))
	}
	inner := append([]string{ref}, params...)
	if takes {
		inner = append(inner, noChildren)
	}
	return "((" + strings.Join(params, ", ") + ") => (b) => b.component(" + strings.Join(inner, ", ") + "))(" + strings.Join(args, ", ") + ")"
}

// renderValue writes @v, a component value rendered where it stands.
func (bb *blockBuilder) renderValue(e ast.Expr) {
	if e == nil {
		return
	}
	if !bb.r.isComponent(bb.r.pkg.Info.TypeOf(e)) {
		bb.failGo(e.Pos(), stopComponent)
		return
	}
	v := bb.componentValue(e)
	bb.allow("componentValue")
	bb.scoped(bb.scope("c"), func() { bb.write(v + "(b)") })
}

// templatePos returns the template position of p, a position in the
// generated Go.
func (r *rewriter) templatePos(p token.Pos) parser.Position {
	at := r.source(p)
	return parser.Position{Line: at.line, Col: at.col}
}
