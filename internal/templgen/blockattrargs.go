package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Attributes passed on (blockspread.go): a handler or a trigger of package
// on passed to a component is the caller's marker, written where the
// caller makes the value, with the caller's table entry and captures, as
// attribute text the component spreads; Join of attribute values is their
// texts in order, as rx.Join lists its parts' attributes:
//
//	@Dialog(Join(r.Attr(), on.Close(func() { … })))
//	o += b.component(REF, (b.refAttr(v_r) + b.on("e", "close", "KEY.N", [c0])));
//
// The server builds a handler's marker when the component spreads it; the
// browser when the caller makes it, which binds alike while the component
// spreads it where the marker was made: attributes that may hold one,
// a parameter or a local made of a handler, stop when spread or passed on
// inside a for loop they were not made in, whose rows bind markers of
// their own.

// The phrases of attributes passed on.
const (
	stopAttrsLoop = "uses %s inside a for loop, attributes made outside it that may hold a handler or a trigger: make them inside the loop, or spread them outside it"
	stopAttrsFunc = "spreads %s, attributes a Go function makes: write the templ.Attributes literal in the template"
	stopAttrsMade = "makes a component value of %s with attributes that may hold a handler or a trigger: call the component with @ where it renders"
)

// attributesCall returns the JavaScript of call, attributes spread or
// passed on, with the key of its construct: a handler or a trigger of
// package on, or Join; false for any other call.
func (bb *blockBuilder) attributesCall(call *ast.CallExpr) (string, string, bool) {
	if m := bb.r.nested[call]; m != nil {
		at := bb.r.templatePos(call.Pos())
		switch m.m.kind {
		case onKind, wrapKind:
			bb.allow("attrsArg")
			bb.tables(m)
			return bb.handlerText(m, call, at), "attrsArg", true
		case triggerKind:
			bb.allow("attrsArg")
			bb.tables(m)
			return bb.triggerText(m, call, at), "attrsArg", true
		}
		return "", "", false
	}
	if rxCall(bb.r.pkg.Info, call) != "Join" || call.Ellipsis.IsValid() {
		return "", "", false
	}
	var parts []string
	for _, a := range call.Args {
		if isNil(bb.r.pkg.Info, a) {
			continue
		}
		v, key, ok := bb.attributesValue(a)
		if !ok {
			bb.failGo(a.Pos(), fmt.Sprintf(stopAttrsValue, types.ExprString(a)))
			return "undefined", "attrsArg", true
		}
		bb.allow(key)
		parts = append(parts, v)
	}
	if len(parts) == 0 {
		return `("")`, "attrsArg", true
	}
	return "(" + strings.Join(parts, " + ") + ")", "attrsArg", true
}

// tables records the table entries of the marker m in the builder's form.
func (bb *blockBuilder) tables(m *nestedMarker) {
	for _, ref := range m.refs {
		bb.table(ref)
	}
}

// carry records that obj, a local or a parameter of attributes, may hold a
// handler or a trigger made at the builder's loop depth.
func (bb *blockBuilder) carry(obj types.Object) {
	if bb.carried == nil {
		bb.carried = map[types.Object]int{}
	}
	bb.carried[obj] = bb.loops
}

// carries reports whether e, attributes, may hold a handler or a trigger:
// it calls one, or reads attributes that may.
func (bb *blockBuilder) carries(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if m := bb.r.nested[n]; m != nil && (m.m.kind == onKind || m.m.kind == wrapKind || m.m.kind == triggerKind) {
				found = true
			}
		case *ast.Ident:
			if _, ok := bb.carried[bb.r.pkg.Info.Uses[n]]; ok {
				found = true
			}
		}
		return !found
	})
	return found
}

// carriedStop stops the builder when obj, read at e, may hold a handler or
// a trigger made outside the for loop it is read in.
func (bb *blockBuilder) carriedStop(obj types.Object, e ast.Expr) {
	if depth, ok := bb.carried[obj]; ok && bb.loops > depth {
		bb.failGo(e.Pos(), fmt.Sprintf(stopAttrsLoop, types.ExprString(e)))
	}
}

// attributesFuncStop returns the stop of a spread of call, attributes a
// function of the module makes, or "".
func (bb *blockBuilder) attributesFuncStop(call *ast.CallExpr) string {
	if call == nil || !isAttributes(bb.r.pkg.Info.TypeOf(call)) {
		return ""
	}
	id, _, _ := callee(nil, nil, call.Fun)
	if fn, ok := bb.r.pkg.Info.Uses[id].(*types.Func); !ok || fn.Type().(*types.Signature).Recv() != nil {
		return ""
	}
	return fmt.Sprintf(stopAttrsFunc, types.ExprString(call))
}
