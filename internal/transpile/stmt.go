package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (t *translator) block(list []ast.Stmt) string { return braces(t.stmts(list)) }

// stmts translates each statement of list; one that leaves nothing, as a
// constant declaration, has no part.
func (t *translator) stmts(list []ast.Stmt) []string {
	var parts []string
	for _, s := range list {
		if js := t.stmt(s); js != "" {
			parts = append(parts, js)
		}
	}
	return parts
}

// braces joins statements into a JavaScript block.
func braces(parts []string) string {
	if len(parts) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(parts, " ") + " }"
}

func (t *translator) stmt(s ast.Stmt) string {
	switch s := s.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.IncDecStmt:
		if js := t.simple(s); js != "" {
			return js + ";"
		}
		return ""
	case *ast.DeclStmt:
		return t.decl(s)
	case *ast.BlockStmt:
		return t.block(s.List)
	case *ast.IfStmt:
		return t.ifStmt(s)
	case *ast.ForStmt:
		return t.forStmt(s)
	case *ast.RangeStmt:
		return t.rangeStmt(s)
	case *ast.SwitchStmt:
		return t.switchStmt(s)
	case *ast.TypeSwitchStmt:
		t.fail(s.Pos(), "type switch statement"+notSupported+"; switch on a value instead, or use if statements")
		return ""
	case *ast.BranchStmt:
		if s.Label == nil && (s.Tok == token.BREAK || s.Tok == token.CONTINUE) {
			return s.Tok.String() + ";"
		}
		if s.Tok == token.FALLTHROUGH {
			t.fail(s.Pos(), "fallthrough"+notSupported+"; repeat the statements or use one case with several values")
			return ""
		}
	case *ast.ReturnStmt:
		switch len(s.Results) {
		case 0:
			return "return;"
		case 1:
			t.sinkAt(s.Results[0], nil, true)
			var want types.Type
			if len(t.results) > 0 {
				want = t.results[len(t.results)-1]
			}
			return "return " + t.valueAs(s.Results[0], want) + ";"
		}
	case *ast.EmptyStmt:
		return ""
	}
	t.reject(s.Pos(), describe(s))
	return ""
}

// simple translates a statement that may stand in a for clause, so it
// returns no semicolon.
func (t *translator) simple(s ast.Stmt) string {
	switch s := s.(type) {
	case *ast.ExprStmt:
		return t.expr(s.X)
	case *ast.AssignStmt:
		return t.assign(s)
	case *ast.IncDecStmt:
		if sel, ok := ast.Unparen(s.X).(*ast.SelectorExpr); ok {
			return t.fieldAssign(sel, func(current string) string {
				return t.fieldUpdate(s, incDecOp(s.Tok), t.typeOf(s.X), current, one(t.typeOf(s.X)))
			})
		}
		v, name := t.target(s.X)
		if v == nil {
			return ""
		}
		return t.update(s, incDecOp(s.Tok), v, name, one(v.Type()))
	}
	t.reject(s.Pos(), describe(s))
	return ""
}

var assignOps = map[token.Token]token.Token{
	token.ADD_ASSIGN: token.ADD,
	token.SUB_ASSIGN: token.SUB,
	token.MUL_ASSIGN: token.MUL,
	token.QUO_ASSIGN: token.QUO,
	token.REM_ASSIGN: token.REM,
}

func (t *translator) assign(s *ast.AssignStmt) string {
	if len(s.Lhs) > 1 && len(s.Lhs) == len(s.Rhs) && (s.Tok == token.ASSIGN || s.Tok == token.DEFINE) {
		return t.assignSeveral(s)
	}
	if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		t.fail(s.Pos(), "assigning several values from one call"+notSupported+": every function the browser calls has one result; return a struct")
		return ""
	}
	lhs, rhs := s.Lhs[0], s.Rhs[0]
	switch s.Tok {
	case token.DEFINE:
		t.sinkAt(rhs, t.definedVar(lhs), false)
		value := t.valueAs(rhs, t.typeOf(lhs))
		id, _ := lhs.(*ast.Ident)
		if id == nil {
			t.reject(lhs.Pos(), "assigning to "+types.ExprString(lhs))
			return ""
		}
		return "let " + t.declare(id) + " = " + value
	case token.ASSIGN:
		if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok {
			return t.fieldAssign(sel, func(string) string { return t.expr(rhs) })
		}
		if id, ok := lhs.(*ast.Ident); ok && id.Name == "_" {
			// Go still evaluates the right side, and so must JavaScript.
			t.sinkAt(rhs, nil, false)
			return t.valueAs(rhs, nil)
		}
		v, name := t.target(lhs)
		t.sinkAt(rhs, v, false)
		return name + " = " + t.valueAs(rhs, t.typeOf(lhs))
	}
	op, known := assignOps[s.Tok]
	if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && known {
		return t.fieldAssign(sel, func(current string) string {
			return t.fieldUpdate(s, op, t.typeOf(lhs), current, t.expr(rhs))
		})
	}
	v, name := t.target(lhs)
	value := t.expr(rhs)
	if !known {
		t.reject(s.TokPos, "operator "+s.Tok.String())
		return ""
	}
	if v == nil {
		return ""
	}
	return t.update(s, op, v, name, value)
}

// definedVar is the variable a defining identifier declares, or nil.
func (t *translator) definedVar(e ast.Expr) *types.Var {
	if id, ok := e.(*ast.Ident); ok {
		v, _ := t.info.Defs[id].(*types.Var)
		return v
	}
	return nil
}

// assignSeveral translates a, b = x, y and a, b := x, y: every value is
// computed, left to right, before any variable changes, then the variables
// are assigned left to right, as Go does; JavaScript's destructuring does
// the same. A := declares its new variables first, which no value can
// read: each Go variable has its own JavaScript name. Each target is a
// plain variable or _, which a := that declares every other target leaves
// as a hole of its one declaration.
func (t *translator) assignSeveral(s *ast.AssignStmt) string {
	var fresh, targets, values []string
	blanks := 0
	for i, lhs := range s.Lhs {
		id, ok := ast.Unparen(lhs).(*ast.Ident)
		v := t.definedVar(lhs)
		switch {
		case !ok:
			t.fail(lhs.Pos(), "assigning to "+types.ExprString(lhs)+" among several values"+notSupported+"; assign it in its own statement")
		case id.Name == "_":
			targets, blanks = append(targets, ""), blanks+1
		case s.Tok == token.DEFINE && t.info.Defs[id] != nil:
			name := t.declare(id)
			fresh, targets = append(fresh, name), append(targets, name)
		default:
			var name string
			v, name = t.target(id)
			targets = append(targets, name)
		}
		t.sinkAt(s.Rhs[i], v, false)
		values = append(values, t.valueAs(s.Rhs[i], t.typeOf(lhs)))
	}
	js := "[" + strings.Join(targets, ", ") + "] = [" + strings.Join(values, ", ") + "]"
	if len(fresh) > 0 && len(fresh)+blanks == len(targets) {
		// One declaration, which the header of a loop takes too.
		return "let " + js
	}
	if len(fresh) > 0 {
		js = "let " + strings.Join(fresh, ", ") + "; " + js
	}
	return js
}

// update writes `x op= value` as `x = x op value`, the same thing when x is
// a plain variable.
func (t *translator) update(s ast.Stmt, op token.Token, v *types.Var, name, value string) string {
	return name + " = " + t.fieldUpdate(s, op, v.Type(), name, value)
}

// target accepts only variables declared inside the expression. A capture
// is a snapshot in the browser, so writing it would change nothing on the
// server.
func (t *translator) target(e ast.Expr) (*types.Var, string) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		t.reject(e.Pos(), "assigning to "+types.ExprString(e))
		return nil, ""
	}
	v, ok := t.info.Uses[id].(*types.Var)
	switch {
	case !ok || v.IsField():
		t.reject(e.Pos(), "assigning to "+id.Name)
	case isComputed(v.Type()):
		t.reject(e.Pos(), "assigning to "+id.Name+", a read-only derived value,")
	case isFunc(v.Type()):
		// Bound once, a function variable can never refer to itself, so
		// recursion, whose depth limits differ between Go and JavaScript,
		// cannot be written.
		t.reject(e.Pos(), "assigning to function variable "+id.Name)
	case !t.inside(v):
		if name, ok := t.owned(id, v); ok {
			return v, name
		}
		if !t.packageVar(e.Pos(), id.Name) {
			t.reject(e.Pos(), "assigning to captured variable "+id.Name)
		}
	default:
		return v, t.name(v)
	}
	return nil, ""
}

func (t *translator) decl(s *ast.DeclStmt) string {
	g, ok := s.Decl.(*ast.GenDecl)
	switch {
	case ok && g.Tok == token.CONST:
		// Every use of a constant is folded to its value.
		return ""
	case !ok || g.Tok != token.VAR:
		t.reject(s.Pos(), describe(s.Decl))
		return ""
	}
	var parts []string
	for _, spec := range g.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			parts = append(parts, t.varSpec(vs)...)
		}
	}
	return strings.Join(parts, " ")
}

func (t *translator) varSpec(vs *ast.ValueSpec) []string {
	if len(vs.Values) > 0 && len(vs.Names) != 1 {
		t.reject(vs.Pos(), "multiple assignment")
		return nil
	}
	var parts []string
	for _, id := range vs.Names {
		v := t.definedVar(id)
		if id.Name != "_" && v != nil && kindOf(v.Type()) == unsupported {
			t.rejectType(id.Pos(), "var of type ", v.Type())
			continue
		}
		if len(vs.Values) == 1 {
			t.sinkAt(vs.Values[0], v, false)
			var want types.Type
			if v != nil {
				want = v.Type()
			}
			value := t.valueAs(vs.Values[0], want)
			if id.Name == "_" {
				parts = append(parts, value+";")
			} else {
				parts = append(parts, "let "+t.declare(id)+" = "+value+";")
			}
			continue
		}
		if id.Name == "_" || v == nil {
			continue
		}
		if zero := t.zero(id, v.Type()); zero != "" {
			parts = append(parts, "let "+t.declare(id)+" = "+zero+";")
		}
	}
	return parts
}

// zero is the zero value of a variable declared without a value, of type
// typ. A function or signal has no usable zero value: calling a nil
// function panics in Go, and so would Get on a zero signal.
func (t *translator) zero(id *ast.Ident, typ types.Type) string {
	switch kindOf(typ) {
	case funcKind:
		t.reject(id.Pos(), "var of function type without a value")
		return ""
	case signalKind:
		t.reject(id.Pos(), "var of signal type without a value")
		return ""
	}
	// varSpec has rejected every unsupported type, so a value type is left.
	return zeroValue(typ)
}

// ifStmt puts an initializer and its if into one block, which limits the
// initializer's scope as Go does.
func (t *translator) ifStmt(s *ast.IfStmt) string {
	var init string
	if s.Init != nil {
		init = t.stmt(s.Init)
	}
	js := "if (" + t.expr(s.Cond) + ") " + t.block(s.Body.List)
	if s.Else != nil {
		js += " else " + t.stmt(s.Else)
	}
	if init != "" {
		js = "{ " + init + " " + js + " }"
	}
	return js
}

// forStmt keeps `let` in the initializer: JavaScript then creates a fresh
// variable per iteration, like Go since 1.22.
func (t *translator) forStmt(s *ast.ForStmt) string {
	var init, cond, post string
	if s.Init != nil {
		init = t.simple(s.Init)
	}
	if s.Cond != nil {
		cond = " " + t.expr(s.Cond)
	}
	if s.Post != nil {
		post = " " + t.simple(s.Post)
	}
	return "for (" + init + ";" + cond + ";" + post + ") " + t.block(s.Body.List)
}

// switchStmt translates an expression switch to `switch (true)`, each case
// a boolean: the translator's own == of the tag and each value, joined by
// ||, or the condition of a tagless case. JavaScript tries the cases in
// source order until one matches and runs default only when none does,
// wherever it stands, as Go does, and || stops at the first matching value.
// Each case ends in break, since JavaScript falls through and Go does not; a
// break in a case ends the switch in both. The tag is evaluated once, into
// a variable, before any case; the initializer shares its block, which
// limits its scope as Go does.
func (t *translator) switchStmt(s *ast.SwitchStmt) string {
	before := len(t.errs)
	var head []string
	if s.Init != nil {
		head = append(head, t.stmt(s.Init))
	}
	var tag string
	var tagType types.Type // nil for a tagless switch
	if s.Tag != nil {
		// Go keywords cannot be Go names, so this name meets no user name.
		tag, tagType = t.fresh("switch$"), t.typeOf(s.Tag)
		head = append(head, "let "+tag+" = "+t.expr(s.Tag)+";")
	}
	var cases []string
	for _, c := range s.Body.List {
		clause := c.(*ast.CaseClause)
		label := "default"
		if clause.List != nil {
			values := make([]string, len(clause.List))
			for i, e := range clause.List {
				// case nil of an optional tag compares with null.
				values[i] = t.valueAs(e, tagType)
				if s.Tag != nil && len(t.errs) == before {
					values[i] = t.operate(e.Pos(), token.EQL, tagType, tag, values[i])
				}
			}
			label = "case " + strings.Join(values, " || ")
		}
		cases = append(cases, label+": "+t.block(clause.Body)+" break;")
	}
	js := "switch (true) " + braces(cases)
	if len(head) > 0 {
		js = braces(append(head, js))
	}
	return js
}

// fieldUpdate is update for a struct field: current op value.
func (t *translator) fieldUpdate(s ast.Stmt, op token.Token, typ types.Type, current, value string) string {
	if a, ok := s.(*ast.AssignStmt); ok && op == token.MUL && kindOf(typ) == floatKind && !t.browserOnly() {
		// No conversion can stand around x *= y, so Go may fuse it with
		// an addition after it, also one of a later statement.
		x, y := types.ExprString(a.Lhs[0]), types.ExprString(a.Rhs[0])
		if _, ok := ast.Unparen(a.Rhs[0]).(*ast.BinaryExpr); ok {
			y = "(" + y + ")"
		}
		if t.current() != nil {
			t.fail(a.TokPos, x+" *= on float64"+notSupported+"; write "+x+" = float64("+x+"*"+y+")")
			return ""
		}
		// The caller wraps the product written out (JS.FloatProducts).
		t.fail(a.TokPos, x+" *= on float64"+notSupported+": Go may fuse the product with an addition after it; write "+x+" = "+x+" * "+y)
		return ""
	}
	return t.operate(s.Pos(), op, typ, current, value)
}

// browserOnly reports code that only the browser runs, so that no render
// of the server is compared with it: a handler's literal or a shared body,
// outside the body of a package function, which a value may call too.
func (t *translator) browserOnly() bool {
	return t.current() == nil && (t.sharing() || t.handlerRoot())
}

func incDecOp(tok token.Token) token.Token {
	if tok == token.DEC {
		return token.SUB
	}
	return token.ADD
}

// one is the constant 1 of a numeric type.
func one(typ types.Type) string {
	if kindOf(typ) == floatKind {
		return "1"
	}
	return "1n"
}

// rangeStmt translates a range loop over a slice, over an int n, which
// counts from 0 to n-1, or over a string's runes, each with the byte offset
// where it starts. The operand is evaluated once, as in Go; each
// iteration declares its own index and value, so a closure keeps the values
// of its iteration and an assignment to them does not change the loop.
func (t *translator) rangeStmt(s *ast.RangeStmt) string {
	k, ok := t.ranged(s, true)
	if !ok {
		return ""
	}
	// Go keywords cannot be Go names, so these names meet no user name.
	list, i := t.fresh("range$"), t.fresh("for$")
	bound, operand := list+".length", t.expr(s.X)
	key, value := i, list+"["+i+"]"
	switch k {
	case intKind:
		bound = list
	case stringKind:
		// Each rune with the byte offset it starts at ($.runes).
		operand = "$.runes(" + operand + ")"
		key, value = value+"[0]", value+"[1]"
	}
	head := "for (let " + list + " = " + operand + ", " + i + " = 0n; " +
		i + " < " + bound + "; " + i + "++) "
	var decls []string
	if id, ok := s.Key.(*ast.Ident); ok && id.Name != "_" {
		decls = append(decls, "let "+t.declare(id)+" = "+key+";")
	}
	if id, ok := s.Value.(*ast.Ident); ok && id.Name != "_" {
		decls = append(decls, "let "+t.declare(id)+" = "+value+";")
	}
	return head + "{ " + strings.Join(append(decls, t.block(s.Body.List)), " ") + " }"
}

// ranged checks a range loop: its operand is a slice, or an int (Go 1.22),
// or, when runes is set, a string, and it declares its variables. It
// returns the operand's kind, or rejects the loop with what to write
// instead.
func (t *translator) ranged(s *ast.RangeStmt, runes bool) (kind, bool) {
	typ := t.typeOf(s.X)
	k := kindOf(typ)
	if k != sliceKind && k != intKind && !(runes && k == stringKind) {
		msg := typeRefusal("range loop over ", typ)
		switch u := typ.Underlying().(type) {
		case *types.Map:
			msg += ": a map's order differs between runs; range a slice in the order wanted"
		case *types.Chan:
			msg += ": a render cannot wait on a channel; load the values in a resource"
		case *types.Signature:
			msg += ": a function iterator runs Go code the browser does not have; " +
				"collect its values into a slice where the data is loaded"
		case *types.Basic:
			if u.Info()&types.IsString != 0 {
				msg += ": a template's own loop runs over a slice or an int; " +
					"range strings.Split(s, \"\"), whose elements are its characters, or range over the string in a function the template calls"
			}
		}
		t.fail(s.Pos(), msg)
		return k, false
	}
	if s.Tok == token.ASSIGN {
		t.reject(s.Pos(), "range loop assigning to existing variables")
		return k, false
	}
	return k, true
}
