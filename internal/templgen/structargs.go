package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// Components in an options struct (blockchildren.go): a component's
// parameter of a struct type that holds components among its values,
//
//	@Modal(ModalOptions{Title: "t", Actions: Buttons()})
//
// takes a struct literal written at the call, which the builder makes as
// the translator makes a struct, its component fields component values:
//
//	({"Title": ("t"), "Actions": ((a0) => (b) => b.component(REF, a0))(...), "Count": 0n})
//
// The callee renders a component field of its parameter, @o.Actions, or
// passes it, or the whole parameter, on; it reads value fields through the
// translator's field paths. Nothing else can reach such a value: the
// translator refuses the struct type as a capture, a signal's value, a
// resource's argument and an operand (a comparison of a part with nil
// included), so a struct holding components never crosses the wire and is
// only rendered where it was built.

// The phrases of the components in options structs that stop a block.
const (
	stopStructPart  = "builds %s without %s, a component it holds: give every component field at the call"
	stopStructValue = "passes %s, a struct holding components, which the browser builds only at the call: write the struct literal in the call, as %s{...}"
	stopStructShape = "passes %s{...}, a struct holding components with an embedded or unexported field: give the component a struct of exported fields"
	stopStructField = "builds %s, whose field %s has a type the browser cannot hold: give the component a struct of values and components"
)

// componentStruct reports whether t is a struct type that holds a
// component among its fields.
func (r *rewriter) componentStruct(t types.Type) bool {
	s, ok := underlyingStruct(t)
	if !ok {
		return false
	}
	for f := range s.Fields() {
		if r.isComponent(f.Type()) {
			return true
		}
	}
	return false
}

func underlyingStruct(t types.Type) (*types.Struct, bool) {
	if t == nil {
		return nil, false
	}
	s, ok := t.Underlying().(*types.Struct)
	return s, ok
}

// structArgument returns the JavaScript of a, given to a component's
// parameter of t, a struct type that holds components: a struct literal
// written at the call, or a parameter or local of the template passed on;
// or stops the builder.
func (bb *blockBuilder) structArgument(a ast.Expr, t types.Type) string {
	text := types.ExprString(a)
	name := types.TypeString(t, bb.r.qualifier)
	switch x := ast.Unparen(a).(type) {
	case *ast.Ident:
		if local, ok := bb.locals[bb.r.pkg.Info.Uses[x]]; ok {
			bb.allow("structComponent")
			return local
		}
	case *ast.CompositeLit:
		return bb.structLiteral(x, t, name)
	}
	bb.failGo(a.Pos(), fmt.Sprintf(stopStructValue, text, name))
	return "undefined"
}

// structLiteral returns the JavaScript of lit, a literal of t, written
// name, as the translator writes a struct literal: its elements in source
// order, the order Go evaluates them in, then the zero of every value
// field left out.
func (bb *blockBuilder) structLiteral(lit *ast.CompositeLit, t types.Type, name string) string {
	s, _ := underlyingStruct(t)
	for f := range s.Fields() {
		if f.Embedded() || !f.Exported() {
			bb.failGo(lit.Pos(), fmt.Sprintf(stopStructShape, name))
			return "undefined"
		}
	}
	given := map[string]bool{}
	var parts []string
	for i, elt := range lit.Elts {
		f, value := s.Field(i), elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			f, _ = bb.r.pkg.Info.Uses[identOf(kv.Key)].(*types.Var)
			value = kv.Value
		}
		if f == nil {
			bb.failGo(elt.Pos(), fmt.Sprintf(stopStructShape, name))
			return "undefined"
		}
		given[f.Name()] = true
		js := ""
		if bb.r.isComponent(f.Type()) {
			js = bb.componentValue(value)
		} else {
			js, _ = bb.js(value, true)
		}
		parts = append(parts, transpile.Quote(f.Name())+": "+js)
	}
	for f := range s.Fields() {
		switch {
		case given[f.Name()]:
		case bb.r.isComponent(f.Type()):
			bb.failGo(lit.Pos(), fmt.Sprintf(stopStructPart, name, f.Name()))
			return "undefined"
		default:
			zero, ok := transpile.ZeroValue(f.Type())
			if !ok {
				bb.failGo(lit.Pos(), fmt.Sprintf(stopStructField, name, f.Name()))
				return "undefined"
			}
			parts = append(parts, transpile.Quote(f.Name())+": "+zero)
		}
	}
	bb.allow("structComponent")
	return "({" + strings.Join(parts, ", ") + "})"
}

// fieldComponent returns the JavaScript of sel, a component field of a
// parameter or local of the template that holds a struct of components,
// and true; false for any other field.
func (bb *blockBuilder) fieldComponent(sel *ast.SelectorExpr) (string, bool) {
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return "", false
	}
	obj := bb.r.pkg.Info.Uses[id]
	local, ok := bb.locals[obj]
	if !ok || !bb.r.componentStruct(obj.Type()) {
		return "", false
	}
	bb.allow("structComponent")
	return local + jsPath("."+sel.Sel.Name), true
}
