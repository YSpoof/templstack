package templgen

import (
	"go/ast"
	"go/types"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Element references and derived values in a block or a page's view
// (blockjs.go). Ref, State and Derived take identities from one counter on
// the server, in call order (internal/render/scope.go); the builder calls
// them where the server does, so a view counts them alike (pageSlots) and a
// block adopts the State and Ref identities its end comment lists
// (blockState):
//
//	{{ r := Ref(ctx) }}             const v_r = b.ref();
//	{ r.Attr()... }                 o += b.refAttr(v_r);
//	{{ d := Derived(ctx, expr) }}   const v_d = b.derived("KEY.N", [CAPTURES]);
//
// A ref's Attr is attribute text, written where it is spread, or passed on
// to a component that spreads it; b.refAttr throws on a second placement in
// one render, as the server's Attr panics. A Derived the rewrite left as it
// was, reading no state, stops: the browser has no expression to recompute.

// stopDerivedConstant is the phrase of a Derived that reads no state.
const stopDerivedConstant = "declares a derived value that reads no state: write {{ x := expr }}"

// refDeclaration writes {{ r := Ref(ctx) }}, declaring obj, at at.
func (bb *blockBuilder) refDeclaration(obj types.Object, at parser.Position) {
	if bb.c.shard {
		bb.fail(at, stopShardState)
		return
	}
	bb.allow("ref")
	bb.line("const " + bb.local(obj) + " = b.ref();")
}

// derivedDeclaration writes {{ d := Derived(ctx, expr) }}, declaring obj, of
// call at at, which the rewrite made a DerivedRef.
func (bb *blockBuilder) derivedDeclaration(obj types.Object, call *ast.CallExpr, at parser.Position) {
	m := bb.r.nested[call]
	if m == nil || len(m.refs) == 0 {
		bb.fail(at, stopDerivedConstant)
		return
	}
	bb.allow("derived")
	bb.table(m.refs[0])
	bb.line("const " + bb.local(obj) + " = b.derived(" + transpile.Quote(m.refs[0]) + ", " + bb.captureList(m.js[0], call.Pos()) + ");")
}

// refAttr returns the JavaScript of call when it is the Attr of an element
// reference, attribute text, else false.
func (bb *blockBuilder) refAttr(call *ast.CallExpr) (string, bool) {
	if call == nil || len(call.Args) > 0 {
		return "", false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Attr" {
		return "", false
	}
	if s := bb.r.pkg.Info.Selections[sel]; s == nil || s.Kind() != types.MethodVal || !isRxNamed(s.Recv(), "ElementRef") {
		return "", false
	}
	id := identOf(sel.X)
	obj, _ := bb.r.pkg.Info.Uses[id].(*types.Var)
	if obj == nil {
		return "", false
	}
	// The translator takes a ref only as the receiver of its methods.
	return "b.refAttr(" + bb.captureVar(obj, id) + ")", true
}
