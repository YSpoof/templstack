package transpile

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

func (t *translator) expr(e ast.Expr) string {
	if tv := t.info.Types[e]; tv.Value != nil {
		return t.constant(e, tv)
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return t.expr(e.X)
	case *ast.Ident:
		return t.ident(e)
	case *ast.UnaryExpr:
		return t.unary(e)
	case *ast.BinaryExpr:
		return t.binary(e)
	case *ast.CallExpr:
		return t.call(e)
	case *ast.FuncLit:
		return t.funcLit(e)
	case *ast.CompositeLit:
		return t.compositeLit(e)
	case *ast.StarExpr:
		if kindOf(t.typeOf(e.X)) == optionalKind {
			return "$.deref(" + t.expr(e.X) + ")"
		}
		t.reject(e.Pos(), describe(e))
	case *ast.IndexExpr:
		switch kindOf(t.typeOf(e.X)) {
		case sliceKind:
			// $.index panics with Go's message when the index is out of range.
			return "$.index(" + t.expr(e.X) + ", " + t.expr(e.Index) + ")"
		case stringKind:
			t.fail(e.Pos(), "indexing a string"+notSupported+
				": Go reads a byte, which may be part of a character; range over its runes, or use strings.HasPrefix or strings.Index")
		default:
			t.reject(e.Pos(), "indexing a "+typeName(t.typeOf(e.X)))
		}
	case *ast.SliceExpr:
		if kindOf(t.typeOf(e.X)) == stringKind {
			// Go cuts bytes: a cut inside a character leaves bytes that
			// are no UTF-8, which no JavaScript string holds.
			t.fail(e.Pos(), "slicing a string"+notSupported+
				": Go cuts bytes, and a cut inside a character makes a text the browser cannot hold; "+
				"take it apart with strings.Split or strings.Index and strings.ReplaceAll, or range over its runes")
			break
		}
		t.fail(e.Pos(), "slicing a "+typeName(t.typeOf(e.X))+notSupported+
			"; build the part with a loop and append, or with rx.Without")
	case *ast.SelectorExpr:
		if v, ok := t.info.Uses[e.Sel].(*types.Var); ok && !v.IsField() && t.packageVar(e.Pos(), types.ExprString(e)) {
			// A variable of another package, pkg.V.
			break
		}
		if js, ok := t.pathRead(e); ok {
			return js
		}
		if js, ok := t.fieldRead(e); ok {
			return js
		}
		if t.rejectHandle(e.Pos(), types.ExprString(e), t.typeOf(e)) {
			break
		}
		if fn, ok := t.info.Uses[e.Sel].(*types.Func); ok {
			if _, ok := t.declOf(fn); ok {
				t.reject(e.Pos(), "using "+t.what(fn)+" except to call it")
				break
			}
		}
		t.reject(e.Pos(), "selector "+types.ExprString(e))
	default:
		t.reject(e.Pos(), describe(e))
	}
	return ""
}

func (t *translator) ident(id *ast.Ident) string {
	switch obj := t.info.Uses[id].(type) {
	case *types.Var:
		if obj.IsField() {
			break
		}
		if t.rejectHandle(id.Pos(), id.Name, obj.Type()) {
			return ""
		}
		if t.inside(obj) && isEvent(obj.Type()) {
			// An event exists only during its handler in the browser, so it
			// must not be stored, passed on or compared.
			t.reject(id.Pos(), "using the event "+id.Name+" except to call its methods")
			return ""
		}
		if t.inside(obj) {
			return t.name(obj)
		}
		if isFunc(obj.Type()) && t.current() == nil {
			return t.sharedValue(id, obj)
		}
		return t.capture(id, obj)
	case *types.Nil:
		t.reject(id.Pos(), "nil")
		return ""
	case *types.Func:
		if _, ok := t.declOf(obj); ok {
			t.reject(id.Pos(), "using "+t.what(obj)+" except to call it")
			return ""
		}
	}
	t.reject(id.Pos(), "identifier "+id.Name)
	return ""
}

// rejectHandle rejects using name, of type typ, as a value when it is a
// procedure, an element reference, a shard, a form or a resource: handles
// that the browser only uses through their methods. It reports whether it
// did.
func (t *translator) rejectHandle(pos token.Pos, name string, typ types.Type) bool {
	switch {
	case isProc(typ):
		// A procedure is a name the server knows; the browser can only
		// call it.
		t.reject(pos, "using the procedure "+name+" except to call Call")
	case isRef(typ):
		// A ref names an element only the browser has; it has no value.
		t.reject(pos, "using the element reference "+name+" except to call its methods")
	case isShard(typ):
		// A shard's state is the browser's; the value itself has no use
		// there.
		t.reject(pos, "using the shard "+name+" except to read Pending or Failed or to call Refresh")
	case isForm(typ):
		t.reject(pos, "using the form "+name+" except to read Error, Pending, Failed, Progress, Sent or Total or to call Reset or Cancel")
	case IsResource(typ):
		// A resource is a name the server knows; the browser reads it
		// through its methods.
		t.reject(pos, "using the resource "+name+" except to call Get, Pending, Failed or Refresh")
	default:
		return false
	}
	return true
}

// capture turns a variable declared outside the expression into a
// parameter. Only values that can travel to the browser qualify: a function
// has no wire form.
func (t *translator) capture(id *ast.Ident, v *types.Var) string {
	if t.packageVar(id.Pos(), id.Name) {
		return ""
	}
	if !t.carries(v.Type()) {
		t.rejectType(id.Pos(), fmt.Sprintf("capturing %s of type ", v.Name()), v.Type())
		return ""
	}
	return t.addCapture(id.Pos(), v, id.Name)
}

// pureCapture refuses, in a function value, a capture that is not a value
// or a function value (funcvalue.go): a signal, a form, a resource or
// another handle would make the function read state. It reports whether
// the capture may stand.
func (t *translator) pureCapture(pos token.Pos, goExpr string, typ types.Type) bool {
	if !t.funcValue || kindOf(typ).value() || kindOf(typ) == funcKind {
		return true
	}
	t.fail(pos, "capturing "+goExpr+" of type "+typeName(typ)+" in a function value"+notSupported+
		": a function given as a value reads only values; pass what it reads as a parameter")
	return false
}

// carries reports a type a capture may have: a value that travels or a
// signal, and under BrowserLocals any value.
func (t *translator) carries(typ types.Type) bool {
	return isSignal(typ) || travels(typ) || t.browserLocals && kindOf(typ).value()
}

// addCapture records v with goExpr, the Go expression that names it at the
// expression's place, at pos. Every capture passes here or through
// capturePath, so packageVar refuses each one inside a called function.
func (t *translator) addCapture(pos token.Pos, v *types.Var, goExpr string) string {
	if t.packageVar(pos, goExpr) || !t.sameAtUse(pos, goExpr, v) || !t.pureCapture(pos, goExpr, v.Type()) {
		return ""
	}
	if !slices.Contains(t.captures, v) {
		t.captures = append(t.captures, v)
		t.captureExprs = append(t.captureExprs, goExpr)
		t.params = append(t.params, t.name(v))
	}
	return t.name(v)
}

func (t *translator) unary(e *ast.UnaryExpr) string {
	switch k := kindOf(t.typeOf(e.X)); {
	case e.Op == token.ADD && (k == intKind || k == floatKind):
		return t.expr(e.X)
	case e.Op == token.SUB && k == intKind:
		return wrapInt(t.typeOf(e.X), "$.neg("+t.expr(e.X)+")")
	case e.Op == token.SUB && k == floatKind:
		return "(-" + t.expr(e.X) + ")"
	case e.Op == token.NOT && k == boolKind:
		return "(!" + t.expr(e.X) + ")"
	}
	if e.Op == token.AND {
		t.fail(e.Pos(), "taking the address of a value"+notSupported+": the browser holds no pointers; pass the value")
		return ""
	}
	t.reject(e.Pos(), "operator "+e.Op.String()+" on "+typeName(t.typeOf(e.X)))
	return ""
}

func (t *translator) binary(e *ast.BinaryExpr) string {
	before := len(t.errs)
	x, y := t.beside(e.X, e.Y), t.beside(e.Y, e.X)
	if len(t.errs) > before {
		// The operand error already explains the problem.
		return ""
	}
	operand := t.operandType(e)
	js := t.operate(e.OpPos, e.Op, operand, x, y)
	if e.Op == token.MUL && kindOf(operand) == floatKind {
		// Constant products never get here: expr writes them as literals.
		switch {
		case t.current() != nil && !t.wrapped[e]:
			// The generator rewrites the expression, not the function's
			// file, so the product must stand in a conversion already.
			t.fail(e.OpPos, "multiplying float64 values outside float64(...)"+notSupported+"; write float64("+types.ExprString(e)+")")
		case t.current() == nil && !t.sharing():
			// A shared body runs as a handler only, in the browser:
			// nothing compares it with a render.
			t.products = append(t.products, e)
		}
	}
	return js
}

// beside translates e, an operand of a binary expression whose other
// operand is other: nil beside an optional value is null.
func (t *translator) beside(e, other ast.Expr) string {
	if kindOf(t.typeOf(other)) == optionalKind {
		return t.valueAs(e, t.typeOf(other))
	}
	return t.expr(e)
}

// operandType is the type both operands share. An untyped operand takes
// the type of the other one, as in Go.
func (t *translator) operandType(e *ast.BinaryExpr) types.Type {
	x := t.typeOf(e.X)
	if b, ok := x.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		if y := t.typeOf(e.Y); y != nil {
			return y
		}
	}
	return x
}

var intHelpers = map[token.Token]string{
	token.ADD: "add",
	token.SUB: "sub",
	token.MUL: "mul",
	token.QUO: "div",
	token.REM: "rem",
}

// operator maps a Go binary operator on operands of kind k to JavaScript.
// Every infix result is parenthesized, so no precedence table is needed.
func operator(op token.Token, k kind, x, y string) (string, bool) {
	infix := func(js string) string { return "(" + x + " " + js + " " + y + ")" }
	switch op {
	case token.LAND, token.LOR:
		if k == boolKind {
			return infix(op.String()), true
		}
	case token.EQL, token.NEQ:
		if k.scalar() || k == optionalKind {
			// === and !==: no conversion of either operand.
			return infix(op.String() + "="), true
		}
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		switch k {
		case intKind, floatKind:
			return infix(op.String()), true
		case stringKind:
			// JavaScript orders strings by UTF-16 unit, Go by byte.
			return "($.cmp(" + x + ", " + y + ") " + op.String() + " 0)", true
		}
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		switch {
		case k == intKind:
			return "$." + intHelpers[op] + "(" + x + ", " + y + ")", true
		case k == floatKind && op != token.REM, k == stringKind && op == token.ADD:
			return infix(op.String()), true
		}
	}
	return "", false
}

// describe names a construct that has no case of its own.
func describe(n ast.Node) string {
	switch n := n.(type) {
	case *ast.CompositeLit:
		return "composite literal"
	case *ast.StarExpr:
		return "pointer dereference"
	case *ast.TypeAssertExpr:
		return "type assertion"
	case *ast.IndexListExpr:
		return "generic instantiation"
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType,
		*ast.StructType, *ast.InterfaceType:
		return "type expression"
	case *ast.SelectStmt:
		return "select statement"
	case *ast.RangeStmt:
		return "range loop"
	case *ast.DeferStmt:
		return "defer statement"
	case *ast.GoStmt:
		return "go statement"
	case *ast.SendStmt:
		return "send statement"
	case *ast.LabeledStmt:
		return "label"
	case *ast.BranchStmt:
		if n.Label != nil && n.Tok != token.GOTO {
			return "labeled " + n.Tok.String()
		}
		return n.Tok.String() + " statement"
	case *ast.GenDecl:
		return n.Tok.String() + " declaration"
	}
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

// operate is the translator's op of x and y, both of type typ.
func (t *translator) operate(pos token.Pos, op token.Token, typ types.Type, x, y string) string {
	if comparesPointers(op, typ, x, y) {
		t.fail(pos, pointerComparison(typ))
		return ""
	}
	if js, ok := structEqual(op, typ, x, y); ok {
		return js
	}
	js, ok := operator(op, kindOf(typ), x, y)
	if !ok {
		t.reject(pos, "operator "+op.String()+" on "+typeName(typ))
	}
	return wrapResult(op, typ, js)
}

// Equal translates x == y, both of type typ, as the translator's == does,
// and reports whether it can: a block's switch compares its tag so.
func Equal(typ types.Type, x, y string) (string, bool) {
	if comparesPointers(token.EQL, typ, x, y) {
		return "", false
	}
	if js, ok := structEqual(token.EQL, typ, x, y); ok {
		return js, true
	}
	return operator(token.EQL, kindOf(typ), x, y)
}

// comparesPointers reports x op y, both of type typ, where Go compares
// pointers: == or != on two optional values, neither of them nil, or on
// structs that hold one (holdsOptional).
func comparesPointers(op token.Token, typ types.Type, x, y string) bool {
	return (op == token.EQL || op == token.NEQ) && x != "null" && y != "null" && holdsOptional(typ)
}

// PointerComparison says why == on two values of type typ is refused when
// typ holds optional values (pointerComparison), else "".
func PointerComparison(typ types.Type) string {
	if !holdsOptional(typ) {
		return ""
	}
	return pointerComparison(typ)
}

// pointerComparison says why comparing two values of type typ, which
// holds optional values, is refused.
func pointerComparison(typ types.Type) string {
	if kindOf(typ) == optionalKind {
		return "comparing two optional " + typeName(pointee(typ)) + "s" + notSupported + ": Go compares the pointers; compare each with nil, then their values"
	}
	return "comparing two " + typeName(typ) + " values, which hold optional values," + notSupported + ": Go compares the pointers inside; compare the fields"
}

// wrapResult reduces js, the result of x op y on operands of type typ, to
// the range of typ when op is arithmetic that can leave it (ints.go). A
// remainder never does.
func wrapResult(op token.Token, typ types.Type, js string) string {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.QUO:
		if kindOf(typ) == intKind {
			return wrapInt(typ, js)
		}
	}
	return js
}
