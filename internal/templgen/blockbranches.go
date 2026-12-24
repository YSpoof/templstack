package templgen

import (
	"cmp"
	"go/ast"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// The branches of a block's body or a page's view: if and switch
// (blockjs.go structure).

// body writes a body of branch i of the if or switch named at.
func (bb *blockBuilder) body(nodes []parser.Node, next parser.Node, at string, branch int) {
	bb.depth++
	bb.lazily(func() { bb.scoped(at+"b"+strconv.Itoa(branch), func() { bb.nodes(nodes, next, false) }) })
	bb.depth--
}

func (bb *blockBuilder) ifStatement(n *parser.IfExpression, stmt *ast.IfStmt, next parser.Node) {
	bb.allow("if")
	conds := []parser.Expression{n.Expression}
	bodies := [][]parser.Node{n.Then}
	for _, e := range n.ElseIfs {
		conds = append(conds, e.Expression)
		bodies = append(bodies, e.Then)
	}
	// An initializer opens a JavaScript block around the rest of the
	// chain, where its locals live, as Go scopes them.
	at, first, opened := bb.scope("i"), true, 0
	for i := range conds {
		if i == 1 { // an else if runs only when the conditions before it are false
			bb.lazy++
			defer func() { bb.lazy-- }()
		}
		if stmt == nil {
			bb.fail(conds[i].Range.From, "has an else if the generator cannot find in templ's code")
			return
		}
		if stmt.Init != nil {
			if first {
				bb.line("{")
			} else {
				bb.line("} else {")
			}
			bb.depth++
			opened++
			if !bb.initializer(stmt.Init) {
				return
			}
			first = true
		}
		cond, _ := bb.js(stmt.Cond, true)
		keyword := "} else if ("
		if first {
			keyword = "if ("
		}
		first = false
		bb.line(keyword + cond + ") {")
		bb.body(bodies[i], next, at, i)
		stmt, _ = stmt.Else.(*ast.IfStmt)
	}
	if len(n.Else) > 0 {
		bb.line("} else {")
		bb.body(n.Else, next, at, len(conds))
	}
	bb.line("}")
	for ; opened > 0; opened-- {
		bb.depth--
		bb.line("}")
	}
}

func (bb *blockBuilder) switchStatement(n *parser.SwitchExpression, stmt ast.Stmt, next parser.Node) {
	s, ok := stmt.(*ast.SwitchStmt)
	if !ok {
		bb.fail(n.Expression.Range.From, stopTypeSwitch)
		return
	}
	bb.allow("switch")
	bb.line("{")
	bb.depth++
	if s.Init != nil && !bb.initializer(s.Init) {
		return
	}
	// A tagless switch compares true with each case, as Go does.
	tag, typ := "true", types.Type(types.Typ[types.Bool])
	if s.Tag != nil {
		tag, _ = bb.js(s.Tag, true)
		typ = bb.r.pkg.Info.TypeOf(s.Tag)
	}
	t := "t" + strconv.Itoa(bb.depth)
	bb.line("const " + t + " = " + tag + ";")
	clauses := s.Body.List
	if len(clauses) != len(n.Cases) {
		bb.fail(n.Expression.Range.From, "has cases the generator cannot find in templ's code")
		return
	}
	at, def, first := bb.scope("s"), -1, true
	bb.lazy++ // a case's values run only until one matches
	defer func() { bb.lazy-- }()
	for i, c := range clauses {
		cc := c.(*ast.CaseClause)
		if cc.List == nil {
			def = i
			continue
		}
		var tests []string
		for _, e := range cc.List {
			v := "null" // case nil of an optional tag, as Go compares it
			if !bb.r.pkg.Info.Types[e].IsNil() || !strings.HasPrefix(transpile.Descriptor(typ), "?") {
				v, _ = bb.js(e, true)
			}
			test, ok := transpile.Equal(typ, t, v)
			if !ok {
				bb.failGo(e.Pos(), exprStop+cmp.Or(transpile.PointerComparison(typ), "operator == on "+types.TypeString(typ, bb.r.qualifier)+" is not supported in a reactive expression"))
				return
			}
			tests = append(tests, test)
		}
		keyword := "} else if ("
		if first {
			keyword = "if ("
		}
		first = false
		bb.line(keyword + strings.Join(tests, " || ") + ") {")
		bb.body(n.Cases[i].Children, next, at, i)
	}
	if def >= 0 {
		if first {
			bb.line("{")
		} else {
			bb.line("} else {")
		}
		bb.body(n.Cases[def].Children, next, at, def)
	}
	if !first || def >= 0 {
		bb.line("}")
	}
	bb.depth--
	bb.line("}")
}
