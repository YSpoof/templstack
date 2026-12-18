package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Slices are arrays that translated code never changes (composite.go), so
// two variables that share one stand in for Go's copies. Go's append
// writes into the array of its first argument when it has room, and what a
// program sees then through two slices of one array depends on their
// capacity, which the browser does not have. append is therefore accepted
// only where no other slice can see what it writes:
//
//   - append(x, ...) where x is a fresh slice: a literal, nil, make or
//     such an append, whose array nothing else holds;
//   - s = append(s, ...) and return append(s, ...), where s is a local
//     variable that only ever holds fresh slices: every assignment to it is
//     fresh or such an append of it (freshVar). Each append writes past the
//     length of every copy of s taken before, which therefore never sees
//     it, and s loses its old value: by the assignment, or, for the return,
//     because s is a variable of the function that returns (ownVar).
//
// A parameter, a call's result or another variable may share its array
// with a slice the caller keeps, so appending to it is refused.

// sink is where a call's value goes: assigned to v, or returned.
type sink struct {
	v        *types.Var
	returned bool
}

// sinkAt records that the call e, when it is one, is the whole value
// assigned to v (nil for none) or returned.
func (t *translator) sinkAt(e ast.Expr, v *types.Var, returned bool) {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return
	}
	if t.sinks == nil {
		t.sinks = map[*ast.CallExpr]sink{}
	}
	t.sinks[c] = sink{v, returned}
}

// appendCall translates append(s, values...) in the forms above.
func (t *translator) appendCall(c *ast.CallExpr) string {
	if len(c.Args) == 0 {
		t.reject(c.Pos(), "calling append")
		return ""
	}
	s := c.Args[0]
	if c.Ellipsis.IsValid() && kindOf(t.typeOf(c.Args[1])) == stringKind {
		t.fail(c.Pos(), "appending the bytes of a string"+notSupported+"; append the runes of a range over it")
		return ""
	}
	if !t.freshSlice(s) {
		text := types.ExprString(s)
		id, _ := ast.Unparen(s).(*ast.Ident)
		v, _ := t.info.Uses[id].(*types.Var)
		sk, known := t.sinks[c]
		switch {
		case v == nil || v.IsField() || v.Kind() == types.PackageVar:
			t.fail(c.Pos(), "append to "+text+notSupported+
				": only a local variable can grow; build the slice in one, s = append(s, x), and use s")
			return ""
		case !known || !sk.returned && sk.v != v:
			t.fail(c.Pos(), "append to "+text+", whose result goes to another variable,"+notSupported+
				": Go may share the array of "+text+" with the result, depending on its capacity; write "+text+" = append("+text+", ...)")
			return ""
		case !t.freshVar(v):
			t.fail(c.Pos(), "append to "+text+", which holds a slice from elsewhere (a parameter, a call's result, another variable),"+notSupported+
				": its array may be shared, depending on its capacity; copy it first, as s := append([]T{}, "+text+"...)")
			return ""
		case sk.returned && !t.ownVar(id.Pos(), v):
			t.fail(c.Pos(), "append to "+text+", a variable of the function around the one that returns the result,"+notSupported+
				": each call may write into the same array, depending on its capacity; copy it first, as c := append([]T{}, "+text+"...)")
			return ""
		}
	}
	elem := elem(t.typeOf(c))
	js := t.expr(s)
	if c.Ellipsis.IsValid() {
		return "$.append(" + js + ", " + t.valueAs(c.Args[1], t.typeOf(c)) + ")"
	}
	values := make([]string, len(c.Args)-1)
	for i, a := range c.Args[1:] {
		values[i] = t.valueAs(a, elem)
	}
	return "$.append(" + js + ", [" + strings.Join(values, ", ") + "])"
}

// ownVar reports whether v is a variable of the innermost function, a
// literal or a declaration, around its use at pos. A return of append(v,
// ...) leaves v as it was, so only a function that ends there, with v, may
// write past v's length: a literal that returns append(s, x) of a variable
// s around it would write the same element at each call.
func (t *translator) ownVar(pos token.Pos, v *types.Var) bool {
	var fn ast.Node
	for _, n := range t.pathTo(pos) {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			fn = n
		}
	}
	return fn != nil && within(v.Pos(), fn)
}

// freshSlice reports a slice whose array nothing else holds: a literal, nil, a
// conversion of nil, a make, an append to one of these.
func (t *translator) freshSlice(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return true
	case *ast.Ident:
		return t.isNil(x)
	case *ast.CallExpr:
		if t.info.Types[x.Fun].IsType() {
			return len(x.Args) == 1 && t.freshSlice(x.Args[0])
		}
		b, ok := t.callee(ast.Unparen(x.Fun)).(*types.Builtin)
		if ok && b.Name() == "append" {
			// The copy the refusals advise, append([]T{}, s...): its
			// array is the fresh slice's or a new one.
			return len(x.Args) > 0 && t.freshSlice(x.Args[0])
		}
		return ok && b.Name() == "make"
	}
	return false
}

// freshVar reports a local variable every assignment of which, in the file
// that declares it, is a fresh slice or an append of the variable itself:
// no parameter, range variable or copy of another slice, and no address
// taken.
func (t *translator) freshVar(v *types.Var) bool {
	if v.Kind() != types.LocalVar {
		return false
	}
	if ok, done := t.freshVars[v]; done {
		return ok
	}
	file := t.fileOf(v.Pos())
	ok := file != nil
	is := func(e ast.Expr) bool {
		id, isID := ast.Unparen(e).(*ast.Ident)
		return isID && (t.info.Defs[id] == v || t.info.Uses[id] == v)
	}
	value := func(e ast.Expr) bool {
		if c, isCall := ast.Unparen(e).(*ast.CallExpr); isCall && len(c.Args) > 0 {
			if b, isB := t.callee(ast.Unparen(c.Fun)).(*types.Builtin); isB && b.Name() == "append" && is(c.Args[0]) {
				return true
			}
		}
		return t.freshSlice(e)
	}
	if file != nil {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					if is(l) {
						ok = ok && len(n.Lhs) == len(n.Rhs) && value(n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if is(id) {
						ok = ok && (len(n.Values) == 0 || len(n.Values) == len(n.Names) && value(n.Values[i]))
					}
				}
			case *ast.RangeStmt:
				ok = ok && !(n.Key != nil && is(n.Key)) && !(n.Value != nil && is(n.Value))
			case *ast.UnaryExpr:
				ok = ok && !(n.Op == token.AND && is(n.X))
			}
			return ok
		})
	}
	if t.freshVars == nil {
		t.freshVars = map[*types.Var]bool{}
	}
	t.freshVars[v] = ok
	return ok
}

// fileOf returns the file of the package being translated that holds pos.
func (t *translator) fileOf(pos token.Pos) *ast.File {
	for _, f := range t.files {
		if f.FileStart <= pos && pos < f.FileEnd {
			return f
		}
	}
	return nil
}

// makeCall translates make([]T, n) and make([]T, n, c), the whole value of
// a declaration, an assignment or a return: Go's panics for a negative
// length and a capacity below it, in the browser too; the capacity is
// otherwise unused. Anywhere else the order of its panic among the other
// operations of the expression is not pinned, so it is refused.
func (t *translator) makeCall(c *ast.CallExpr) string {
	typ := t.typeOf(c)
	if kindOf(typ) != sliceKind {
		t.rejectType(c.Pos(), "calling make of ", typ)
		return ""
	}
	if _, ok := t.sinks[c]; !ok {
		t.fail(c.Pos(), "calling make inside an expression"+notSupported+"; make the slice in its own statement, as s := make([]int, n)")
		return ""
	}
	args := []string{t.expr(c.Args[1]), zeroValue(elem(typ))}
	if len(c.Args) == 3 {
		args = append(args, t.expr(c.Args[2]))
	}
	return "$.make(" + strings.Join(args, ", ") + ")"
}

// minMax translates min and max of integers, floats and strings to the
// helpers that follow Go's rules: a not-a-number float wins, -0 is below 0,
// strings order by bytes.
func (t *translator) minMax(c *ast.CallExpr, name string) string {
	if k := kindOf(t.typeOf(c)); k != intKind && k != floatKind && k != stringKind {
		t.rejectType(c.Pos(), "calling "+name+" on ", t.typeOf(c))
		return ""
	}
	return "$." + name + "(" + t.args(c.Args) + ")"
}

// valueAs translates e, a value given where want is expected: an untyped
// nil there is an empty slice, or null for an optional string.
func (t *translator) valueAs(e ast.Expr, want types.Type) string {
	switch {
	case kindOf(want) == sliceKind && t.isNil(e):
		return "[]"
	case kindOf(want) == optionalKind && t.isNil(e):
		return "null"
	}
	return t.expr(e)
}

// isNil reports the untyped nil.
func (t *translator) isNil(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = t.info.Uses[id].(*types.Nil)
	return ok
}
