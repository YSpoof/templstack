package templgen

import (
	"fmt"
	"go/ast"
	"strconv"
	"strings"
)

// publishedUnread is the warning for a resource whose consumer reads write
// fields into the page that the file never reads; %s are the resource, the
// noun, the fields and the verb.
const publishedUnread = "the resource %s is followed by the browser, so its whole result is written into the page: %s %s %s read nowhere in this file; return a view type that holds only what the page shows"

// viewUnread is publishedUnread for a resource that the view of a page
// that navigates in the browser reads; %s are the resource, the page, the
// noun, the fields and the verb.
const viewUnread = "the resource %s is read by the view of page %s, so its whole result reaches the browser on a navigation: %s %s %s read nowhere in this file; return a view type that holds only what the page shows"

// publishedFields warns, once per resource and file, when the result of
// the consumer reads of a resource, or of the reads of the view of a page
// of views that navigates in the browser, holds an exported field the file
// never reads: such a read carries its whole result. A resource that is
// also followed is warned of as followed. A field read counts as for a
// block's captures (fieldUses): a selector in the file or in a function of
// the package it calls, or the result handed whole to a call in a handler.
// It only warns: the author may want the data in the page.
func (r *rewriter) publishedFields(views []pageView) {
	info := r.pkg.Info
	viewOf := map[*ast.CallExpr]string{} // the reads of navigable views, by page
	for _, v := range views {
		if v.navigation != "" {
			continue
		}
		// The reads its reads function lists: a handler's fetch is no
		// navigation's.
		var found []pageRead
		var passed ast.Expr
		readWalk{info: info, reads: &found, passed: &passed}.walk(v.fd.Body)
		for _, read := range found {
			viewOf[read.call] = v.fd.Name.Name
		}
	}
	followed := map[string]bool{} // the resources the browser follows
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && resourceGet(info, call) && r.followed[r.offset(call.Args[0].Pos())] {
			followed[readName(call)] = true
		}
		return true
	})
	if len(followed) == 0 && len(viewOf) == 0 {
		return
	}
	var u *fieldUse
	warned := map[string]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !resourceGet(info, call) {
			return true
		}
		name := readName(call)
		isFollowed := r.followed[r.offset(call.Args[0].Pos())]
		if warned[name] || !isFollowed && (viewOf[call] == "" || followed[name]) {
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
		if isFollowed {
			r.warnAt(call.Pos(), fmt.Sprintf(publishedUnread, name, noun, list, verb))
		} else {
			r.warnAt(call.Pos(), fmt.Sprintf(viewUnread, name, viewOf[call], noun, list, verb))
		}
		return true
	})
}
