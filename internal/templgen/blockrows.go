package templgen

import (
	"go/ast"
	"go/types"

	"github.com/a-h/templ/parser/v2"
)

// Lists of rows (block-rows-rebound-alone): the rows of a for loop of a
// block that the browser renders again one by one (browser/blockRows.js).
// The block's function marks each row, b.row(o.length, KEY) before it and
// b.rowEnd(o.length) after, between b.list() and b.listEnd(), which write
// the comments rx/ref RowsOpen and RowsClose write on the server around
// templ's loop.

// rowList reports whether the for loop n, which templ writes before next,
// is a list of rows: in the block's own body, not in the function of a
// component (whose Go other renders share) nor inside another for loop of
// the block, nor in the children of a call, whose markup is a string of
// its own where o.length is no offset of the block's, nor in a page's view,
// which is no block; its body one element,
// or one call without children of a component of the package whose body is
// one element, after declarations that write nothing; and no space written
// after each row.
func (bb *blockBuilder) rowList(n *parser.ForExpression, next parser.Node) bool {
	if bb.component != "" || bb.loops > 0 || bb.inner > 0 || bb.page {
		return false
	}
	row, ok := oneElement(stripEnds(n.Children))
	if !ok || spaceBetween(row, next) {
		return false
	}
	call, isCall := row.(*parser.TemplElementExpression)
	if !isCall {
		return true
	}
	if len(call.Children) > 0 {
		return false
	}
	_, h := bb.r.calledTemplate(call)
	if h == nil {
		return false
	}
	inner, ok := oneElement(stripAll(h.Children))
	_, isElement := inner.(*parser.Element)
	return ok && isElement
}

// oneElement returns the last of nodes when it is an element or a call of a
// component and every node before it a declaration or a Go comment, which
// write nothing.
func oneElement(nodes []parser.Node) (parser.Node, bool) {
	if len(nodes) == 0 {
		return nil, false
	}
	for _, n := range nodes[:len(nodes)-1] {
		switch n.(type) {
		case *parser.GoCode, *parser.GoComment:
		default:
			return nil, false
		}
	}
	switch last := nodes[len(nodes)-1].(type) {
	case *parser.Element, *parser.TemplElementExpression:
		return last, true
	}
	return nil, false
}

// rowsEdits returns the edits that write RowsOpen and RowsClose around
// templ's statement of a list of rows.
func (bb *blockBuilder) rowsEdits(stmt ast.Stmt) []edit {
	r := bb.r
	return []edit{
		{r.offset(stmt.Pos()), r.offset(stmt.Pos()), checked(r.form("RowsOpen", "", "ctx", "templ_7745c5c3_Buffer")) + "\n"},
		{r.offset(stmt.End()), r.offset(stmt.End()), "\n" + checked(r.form("RowsClose", "", "ctx", "templ_7745c5c3_Buffer"))},
	}
}

// rowParts splits the nodes of a row of body, after the white space at its
// ends, into the declarations before its first State, which write nothing
// and which its key may read, and the rest, which starts with a node other
// than white space.
func (bb *blockBuilder) rowParts(body []parser.Node) (before, rest []parser.Node) {
	list := stripEnds(body)
	i := 0
	for ; i < len(list); i++ {
		if gc, ok := list[i].(*parser.GoCode); ok && !bb.r.declaresState([]parser.Node{gc}) {
			continue
		}
		if _, ok := list[i].(*parser.GoComment); !ok {
			break
		}
	}
	if i < len(list) && isWhitespace(list[i]) {
		i = 0
	}
	return list[:i], list[i:]
}

// keyReads reports whether the key of a row of body (rowKey) reads a
// variable that a {{ }} among later declares.
func (bb *blockBuilder) keyReads(body, later []parser.Node) bool {
	info := bb.r.pkg.Info
	declared := map[types.Object]bool{}
	for _, n := range later {
		if gc, ok := n.(*parser.GoCode); ok {
			for _, s := range bb.r.goStatements(gc) {
				ast.Inspect(s, func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok && info.Defs[id] != nil {
						declared[info.Defs[id]] = true
					}
					return true
				})
			}
		}
	}
	var keys []ast.Expr
	if a, ok := rowKeyAttr(rowElement(body)).(*parser.ExpressionAttribute); ok {
		keys = append(keys, bb.r.goExprAt(a.Expression))
	}
	if call, ok := rowNode(body).(*parser.TemplElementExpression); ok {
		keys = append(keys, bb.r.goExprAt(call.Expression))
	}
	found := false
	for _, e := range keys {
		if e == nil {
			continue
		}
		ast.Inspect(e, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && declared[info.Uses[id]] {
				found = true
			}
			return !found
		})
	}
	return found
}
