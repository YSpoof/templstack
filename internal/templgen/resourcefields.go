package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
	"strings"
)

// publishedUnread is the warning for a resource whose consumer reads write
// fields into the page that the file never reads; %s are the resource, the
// noun, the fields and the verb.
const publishedUnread = "the resource %s is followed by the browser, so its whole result is written into the page: %s %s %s read nowhere in this file; return a view type that holds only what the page shows"

// publishedFields warns, once per resource and file, when the result of
// the consumer reads of a resource holds an exported field the file never
// reads: a consumer read carries its whole result. A field read counts as
// for a block's captures (fieldUses): a selector in the file or in a
// function of the package it calls, or the result handed whole to a call
// in a handler. It only warns: the author may want the data in the page.
func (r *rewriter) publishedFields() {
	if len(r.followed) == 0 {
		return
	}
	info := r.pkg.Info
	var u *fieldUse
	warned := map[string]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !resourceGet(info, call) || !r.followed[r.offset(call.Args[0].Pos())] {
			return true
		}
		name := types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
		if warned[name] {
			return true
		}
		if u == nil {
			u = r.fieldUses([]ast.Node{r.ast}, nil, func(e ast.Expr) bool {
				c, ok := e.(*ast.CallExpr)
				return ok && resourceGet(info, c)
			})
		}
		unread := u.unread(info.TypeOf(call))
		if len(unread) == 0 {
			return true
		}
		warned[name] = true
		noun, verb := "field", "is"
		if len(unread) > 1 {
			noun, verb = "fields", "are"
		}
		list := strings.Join(unread[:min(5, len(unread))], ", ")
		if len(unread) > 5 {
			list += " and " + strconv.Itoa(len(unread)-5) + " more"
		}
		r.warnAt(call.Pos(), fmt.Sprintf(publishedUnread, name, noun, list, verb))
		return true
	})
}
