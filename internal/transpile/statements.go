package transpile

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// Template-level statements: the Go code of a template's {{ }} and the
// initializer and post statements of its if, switch and for nodes run while
// the template renders, on the server and in the browser alike. They are
// translated by the statement translator of function literals, under rules
// of their own (templateRule): a render has no effects, so a template writes
// only its own locals, and never runs a call for its effect.

// Statements translates list, statements written at the level of a
// template, to an arrow function of its captures that runs them and returns
// the final values of Out, in order:
//
//	(c0, c1) => { let x = c0; ...; return [x, y]; }
//
// owns reports whether a variable declared before list is a local of the
// template that list may assign: one declared at template level in the same
// component and, in a block, inside the block. Such a variable is a capture
// whose final value Out lists. A nil owns owns nothing. On failure it
// returns a zero JS and every *Error found, joined with errors.Join.
//
// An initializer of an if or switch is list []ast.Stmt{s.Init}: its Out are
// the variables it declares, which the caller scopes to the node, as Go does.
// So is the initializer of a three-clause for, whose variables the caller
// declares in the loop's header with let, where JavaScript gives each
// iteration its own as Go does, and its post statement, owning them.
func Statements(fset *token.FileSet, info *types.Info, files []*ast.File, list []ast.Stmt, owns func(*types.Var) bool, options ...Option) (JS, error) {
	if info == nil {
		return noInfo("statements")
	}
	return translate(func(whole map[*types.Var]bool) (*translator, string) {
		t := newTranslator(fset, info, files, nil, whole, options)
		t.statements, t.owns, t.writes = true, owns, map[*types.Var]token.Pos{}
		if len(list) > 0 {
			t.start, t.end = list[0].Pos(), list[len(list)-1].End()
		}
		for _, s := range list {
			t.templateRules(s)
		}
		if len(t.errs) > 0 {
			// The statement translator would report the same nodes again.
			return t, ""
		}
		parts := t.stmts(list)
		t.checkOrder(&ast.BlockStmt{List: list})
		t.out = t.outVars(list)
		names := make([]string, len(t.out))
		for i, v := range t.out {
			names[i] = t.name(v)
		}
		return t, strings.Join(append(parts, "return ["+strings.Join(names, ", ")+"];"), " ")
	})
}

// Range translates the operand of a range loop of a template, whose body
// the caller writes: a slice, or an int n, over which the loop counts from
// 0 to n-1 (Go 1.22). Go evaluates the operand once, and so must the
// caller. Any other operand is refused with what to write instead.
func Range(fset *token.FileSet, info *types.Info, files []*ast.File, s *ast.RangeStmt, options ...Option) (JS, error) {
	if info == nil || s == nil {
		return noInfo("a range loop")
	}
	return translate(func(whole map[*types.Var]bool) (*translator, string) {
		t := newTranslator(fset, info, files, s.X, whole, options)
		if _, ok := t.ranged(s, false); !ok {
			return t, ""
		}
		body := t.expr(s.X)
		t.checkOrder(s.X)
		return t, body
	})
}

// owned accepts v, declared before the statements and written at id, as
// a target when the template owns it, and records its first write for Out.
func (t *translator) owned(id *ast.Ident, v *types.Var) (string, bool) {
	if t.owns == nil || t.literals > 0 || !t.owns(v) {
		return "", false
	}
	if at, ok := t.writes[v]; !ok || id.Pos() < at {
		t.writes[v] = id.Pos()
	}
	return t.capture(id, v), true
}

// outVars lists the variables list declares at its top level and those
// declared before it that it assigns, in order of first appearance.
func (t *translator) outVars(list []ast.Stmt) []*types.Var {
	at := maps.Clone(t.writes)
	declare := func(id *ast.Ident) {
		if v, ok := t.info.Defs[id].(*types.Var); ok && id.Name != "_" {
			at[v] = id.Pos()
		}
	}
	for _, s := range list {
		switch s := s.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				for _, l := range s.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						declare(id)
					}
				}
			}
		case *ast.DeclStmt:
			if g, ok := s.Decl.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, spec := range g.Specs {
					for _, id := range spec.(*ast.ValueSpec).Names {
						declare(id)
					}
				}
			}
		}
	}
	out := slices.Collect(maps.Keys(at))
	slices.SortFunc(out, func(a, b *types.Var) int { return cmp.Compare(at[a], at[b]) })
	return out
}

// templateRules checks the template-level rules for s: a render has no
// effects and writes only the template's own locals.
func (t *translator) templateRules(s ast.Stmt) {
	var stack []ast.Node // the nodes around the one visited, within s
	ast.Inspect(s, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if !t.templateRule(n, stack) {
			return false
		}
		stack = append(stack, n)
		return true
	})
}

// templateRule checks n, within the nodes of stack, and reports whether its
// children are to be checked.
func (t *translator) templateRule(n ast.Node, stack []ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncLit:
		t.fail(n.Pos(), "a function literal among other statements of a template: declare a handler alone, as {{ h := func() { … } }}")
		return false
	case *ast.ExprStmt:
		what := "an expression"
		if c, ok := ast.Unparen(n.X).(*ast.CallExpr); ok {
			what = types.ExprString(c.Fun)
		}
		t.fail(n.Pos(), "calls "+what+" for its effect: a template cannot run a call for its effect, "+
			"since a render has none; compute a value with it, or call it in a handler or an effect")
		return false
	case *ast.AssignStmt:
		if len(n.Lhs) > 1 {
			t.severalValues(n.Pos(), exprList(n.Lhs)+" "+n.Tok.String()+" "+exprList(n.Rhs), len(n.Rhs))
			return false
		}
		if n.Tok != token.DEFINE {
			t.templateWrite(n.Lhs[0])
		}
	case *ast.IncDecStmt:
		t.templateWrite(n.X)
	case *ast.ValueSpec:
		if len(n.Names) > 1 && len(n.Values) > 0 {
			var names []string
			for _, id := range n.Names {
				names = append(names, id.Name)
			}
			t.severalValues(n.Pos(), "var "+strings.Join(names, ", ")+" = "+exprList(n.Values), len(n.Values))
			return false
		}
	case *ast.ReturnStmt:
		t.flow(n.Pos(), "return")
	case *ast.LabeledStmt:
		t.flow(n.Pos(), "label")
		return false
	case *ast.BranchStmt:
		t.branch(n, stack)
	case *ast.DeferStmt, *ast.GoStmt:
		word := "defer"
		if _, ok := n.(*ast.GoStmt); ok {
			word = "go"
		}
		t.fail(n.Pos(), word+" at template level: a render starts no goroutine and defers nothing; use an effect")
		return false
	}
	return true
}

// severalValues rejects stmt, which takes several values from values
// expressions.
func (t *translator) severalValues(pos token.Pos, stmt string, values int) {
	if values == 1 {
		t.fail(pos, stmt+" takes two values from one expression, which a template cannot: "+
			"load the data in a resource, whose errors are cx.Fail")
		return
	}
	t.fail(pos, stmt+" assigns several values in one statement: write one assignment per statement")
}

func (t *translator) flow(pos token.Pos, word string) {
	t.fail(pos, word+" at template level: a render runs every statement of its {{ }}; use if and else")
}

// branch accepts break and continue only for a loop or switch within the
// statements: the template's own loops are markup.
func (t *translator) branch(n *ast.BranchStmt, stack []ast.Node) {
	if n.Label != nil || n.Tok == token.GOTO {
		t.flow(n.Pos(), n.Tok.String())
		return
	}
	for _, s := range slices.Backward(stack) {
		switch s.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			if n.Tok == token.BREAK {
				return
			}
		}
	}
	t.fail(n.Pos(), n.Tok.String()+" of a loop or switch outside its {{ }}: a template cannot end its own loops; wrap the markup in if instead")
}

// templateWrite rejects an assignment to lhs unless it is a local of the
// statements or one the template owns.
func (t *translator) templateWrite(lhs ast.Expr) {
	text := types.ExprString(lhs)
	switch x := ast.Unparen(lhs).(type) {
	case *ast.Ident:
		v, ok := t.info.Uses[x].(*types.Var)
		switch {
		case x.Name == "_" || !ok || v.IsField() || t.inside(v):
			// The statement translator's rules apply.
		case kindOf(v.Type()) == signalKind || isComputed(v.Type()):
			t.fail(x.Pos(), "replaces the state "+text+": a template cannot; call its Set in a handler or an effect")
		case v.Kind() == types.PackageVar:
			t.packageWrite(x.Pos(), text)
		case t.owns != nil && t.owns(v):
		case v.Kind() == types.ParamVar || v.Kind() == types.RecvVar || v.Kind() == types.ResultVar:
			t.fail(x.Pos(), "writes parameter "+text+": declare a local, as x := "+text+", and write it")
		default:
			t.notOwned(x.Pos(), text)
		}
	case *ast.SelectorExpr:
		if v, ok := t.info.Uses[x.Sel].(*types.Var); ok && !v.IsField() {
			t.packageWrite(x.Pos(), text)
			return
		}
		t.fail(x.Pos(), "writes the field "+text+": a template writes only whole locals; declare a local with the new value")
	case *ast.IndexExpr:
		t.fail(x.Pos(), "writes the element "+text+": a template writes only whole locals; declare a local with the new value")
	default:
		t.notOwned(lhs.Pos(), text)
	}
}

func (t *translator) packageWrite(pos token.Pos, text string) {
	t.fail(pos, "writes package variable "+text+", which every render shares: declare a local")
}

func (t *translator) notOwned(pos token.Pos, text string) {
	t.fail(pos, "writes "+text+", which this template does not own: declare a local")
}

func exprList(list []ast.Expr) string {
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = types.ExprString(e)
	}
	return strings.Join(parts, ", ")
}
