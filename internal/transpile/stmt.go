package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (t *translator) block(list []ast.Stmt) string {
	var parts []string
	for _, s := range list {
		if js := t.stmt(s); js != "" {
			parts = append(parts, js)
		}
	}
	return braces(parts)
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
			return "return " + t.expr(s.Results[0]) + ";"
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
	if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		t.reject(s.Pos(), "multiple assignment")
		return ""
	}
	lhs, rhs := s.Lhs[0], s.Rhs[0]
	switch s.Tok {
	case token.DEFINE:
		value := t.expr(rhs)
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
			return t.expr(rhs)
		}
		_, name := t.target(lhs)
		return name + " = " + t.expr(rhs)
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
		obj := t.info.Defs[id]
		if id.Name != "_" && obj != nil && kindOf(obj.Type()) == unsupported {
			t.rejectType(id.Pos(), "var of type ", obj.Type())
			continue
		}
		if len(vs.Values) == 1 {
			value := t.expr(vs.Values[0])
			if id.Name == "_" {
				parts = append(parts, value+";")
			} else {
				parts = append(parts, "let "+t.declare(id)+" = "+value+";")
			}
			continue
		}
		if id.Name == "_" || obj == nil {
			continue
		}
		if zero := t.zero(id, obj.Type()); zero != "" {
			parts = append(parts, "let "+t.declare(id)+" = "+zero+";")
		}
	}
	return parts
}

// zero is the zero value of a scalar type. A function or signal has no
// usable zero value: calling a nil function panics in Go, and so would Get
// on a zero signal.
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
	if s.Tag != nil {
		// Go keywords cannot be Go names, so this name meets no user name.
		tag = t.fresh("switch$")
		head = append(head, "let "+tag+" = "+t.expr(s.Tag)+";")
	}
	var cases []string
	for _, c := range s.Body.List {
		clause := c.(*ast.CaseClause)
		label := "default"
		if clause.List != nil {
			values := make([]string, len(clause.List))
			for i, e := range clause.List {
				values[i] = t.expr(e)
				if s.Tag != nil && len(t.errs) == before {
					values[i] = t.operate(e.Pos(), token.EQL, t.typeOf(s.Tag), tag, values[i])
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
	if a, ok := s.(*ast.AssignStmt); ok && op == token.MUL && kindOf(typ) == floatKind && t.current() != nil {
		// No conversion can stand around x *= y, so Go may fuse it.
		x, y := types.ExprString(a.Lhs[0]), types.ExprString(a.Rhs[0])
		if _, ok := ast.Unparen(a.Rhs[0]).(*ast.BinaryExpr); ok {
			y = "(" + y + ")"
		}
		t.fail(a.TokPos, x+" *= on float64"+notSupported+"; write "+x+" = float64("+x+"*"+y+")")
		return ""
	}
	js, ok := operator(op, kindOf(typ), current, value)
	if !ok {
		t.reject(s.Pos(), "operator "+op.String()+" on "+typeName(typ))
	}
	return js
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
