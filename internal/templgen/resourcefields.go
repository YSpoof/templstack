package templgen

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// publishedUnread is the warning for a resource whose consumer reads write
// fields into the page that the file never reads; %s are the resource, the
// noun, the fields and the verb.
const publishedUnread = "the resource %s is followed by the browser, so its whole result is written into the page: %s %s %s read nowhere in this file; return a view type that holds only what the page shows"

// viewUnread is publishedUnread for a resource that the view of a page
// that navigates in the browser reads, by what the page renders; %s are
// the resource, the page, the noun, the fields and the verb.
const viewUnread = "the resource %s is read by the view of page %s, so its whole result reaches the browser on a navigation: %s %s %s read nowhere by the page; return a view type that holds only what the page shows"

// componentUnread is viewUnread for a read of a component that the reads
// of a page's view list (componentreads.go); %s are the resource, the
// read's place, the page, the noun, the fields and the verb.
const componentUnread = "the resource %s is read at %s by a component that the view of page %s renders, so its whole result reaches the browser on a navigation: %s %s %s read nowhere by that component; return a view type that holds only what the page shows"

// publishedFields warns, once per resource and file, when the result of
// the consumer reads of a resource holds an exported field the file never
// reads, or that of the reads of the view of a page of views that
// navigates in the browser one that the page never reads: such a read
// carries its whole result. A resource that is also followed is warned of
// as followed. A field read counts as for a block's captures (fieldUses):
// a selector in the file, for a view's read in the page's function, or in
// a function of the package it calls, or the result handed whole to a call
// in a handler. A view's read counts by the page alone: what another
// template of the file reads of the type, one the server alone renders
// among them, the page's view does not show. It only warns: the author may
// want the data in the page.
func (r *rewriter) publishedFields(views []pageView) {
	info := r.pkg.Info
	viewOf := map[*ast.CallExpr]*ast.FuncDecl{} // the reads of navigable views, by page
	for _, v := range views {
		if v.navigation != "" {
			continue
		}
		// The reads its reads function lists: a handler's fetch is no
		// navigation's.
		found, _ := findReads(info, v.fd)
		for _, read := range found {
			viewOf[read.call] = v.fd
		}
	}
	followed := map[string]bool{} // the resources the browser follows
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && resourceGet(info, call) && r.followed[r.offset(call.Args[0].Pos())] {
			followed[readName(call)] = true
		}
		return true
	})
	r.liftedFields(views, followed)
	if len(followed) == 0 && len(viewOf) == 0 {
		return
	}
	var u *fieldUse                         // of the file
	byPage := map[*ast.FuncDecl]*fieldUse{} // of each page
	warned := map[string]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !resourceGet(info, call) {
			return true
		}
		name := readName(call)
		isFollowed := r.followed[r.offset(call.Args[0].Pos())]
		page := viewOf[call]
		if warned[name] || !isFollowed && (page == nil || followed[name]) {
			return true
		}
		uses := u
		switch {
		case !isFollowed && byPage[page] == nil:
			byPage[page] = r.readFieldUses(page)
			fallthrough
		case !isFollowed:
			uses = byPage[page]
		case u == nil:
			u = r.readFieldUses(r.ast)
			uses = u
		}
		unread := uses.unread(info.TypeOf(call))
		if len(unread) == 0 {
			return true
		}
		warned[name] = true
		noun, verb, list := unreadList(unread)
		if isFollowed {
			r.warnAt(call.Pos(), fmt.Sprintf(publishedUnread, name, noun, list, verb))
		} else {
			r.warnAt(call.Pos(), fmt.Sprintf(viewUnread, name, page.Name.Name, noun, list, verb))
		}
		return true
	})
}

// readFieldUses returns the field reads of span, the file's Go or a
// template's function, and of the functions of the package it calls, the
// result of a resource's Get handed whole to a call in a handler counted
// as read, and what the other calls read of the structs passed to them
// (fieldUses).
func (r *rewriter) readFieldUses(span ast.Node) *fieldUse {
	return r.fieldUses([]ast.Node{span}, nil, func(e ast.Expr) bool {
		c, ok := e.(*ast.CallExpr)
		return ok && resourceGet(r.pkg.Info, c)
	}, true)
}

// handNothing are the packages whose calls hand a struct passed to them to
// no one (passedFields).
var handNothing = []string{rxPath, onPath, templPath, templPath + "/runtime"}

// passedFields counts what call, which calls no function of the package,
// reads of the structs passed to it: a component of another package of the
// module, what its form reads (namedReads), through the components it
// renders; anything the generator cannot read (a Go function, a component
// value, a component of another module or marked //templstack:server, a
// shard placement), every field: the whole value travels, handed over by
// the author. A call of rx, on or templ hands nothing: State holds the
// value by the author's declaration, which a binding of a field does not
// read whole.
func (r *rewriter) passedFields(call *ast.CallExpr, u *fieldUse) {
	if tv := r.pkg.Info.Types[call.Fun]; tv.IsType() || tv.IsBuiltin() {
		return // a conversion or a builtin hands nothing
	}
	if fn := funcOf(r.pkg.Info, call); fn != nil && fn.Pkg() != nil && slices.Contains(handNothing, fn.Pkg().Path()) {
		return
	}
	if f := r.readableForm(call); f != nil {
		for _, name := range f.reads {
			u.named[name] = true
		}
		return
	}
	for _, arg := range call.Args {
		for _, s := range orderedStructs(r.pkg.Info.TypeOf(arg)) {
			u.whole[s.st] = true
		}
	}
}

// readableForm returns the form, for a view, of the component of another
// package of the module that call makes, when the generator reads it: one
// that builds and is not marked //templstack:server; else nil. A package
// whose generation fails gives none, and no error: the call's own builder
// reports it.
func (r *rewriter) readableForm(call *ast.CallExpr) *componentForm {
	fn, g := r.foreignFunc(call), r.f.gen
	if fn == nil || g == nil || !isModuleComponentCall(r.pkg.Info, call) {
		return nil
	}
	dir := g.loader.Dir(fn.Pkg())
	if !r.sameModule(fn.Pkg().Path(), dir) || g.generated(dir) != nil {
		return nil
	}
	f := g.forms[formKey{fn.Pkg().Path() + "." + fn.Name(), true}]
	if f == nil || f.stop != nil || f.server != "" {
		return nil
	}
	return f
}

// liftedFields warns, once per read and file, of the reads of components
// that the views of navigable pages list whose results hold exported
// fields the component never reads (componentreads.go ownUnread),
// at the page; a read of this file of a resource the browser follows is
// warned of as followed.
func (r *rewriter) liftedFields(views []pageView, followed map[string]bool) {
	here := filepath.Base(r.f.templPath) + ":"
	warned := map[string]bool{}
	for _, v := range views {
		if v.navigation != "" {
			continue
		}
		for _, u := range v.lifted {
			if warned[u.at] || strings.HasPrefix(u.at, here) && followed[u.name] {
				continue
			}
			warned[u.at] = true
			noun, verb, list := unreadList(u.fields)
			r.warnAt(v.fd.Name.Pos(), fmt.Sprintf(componentUnread, u.name, u.at, v.fd.Name.Name, noun, list, verb))
		}
	}
}

// unreadList returns the noun, the verb and the list, at most five, of the
// unread fields of a warning.
func unreadList(unread []string) (noun, verb, list string) {
	noun, verb = "field", "is"
	if len(unread) > 1 {
		noun, verb = "fields", "are"
	}
	list = strings.Join(unread[:min(5, len(unread))], ", ")
	if len(unread) > 5 {
		list += " and " + strconv.Itoa(len(unread)-5) + " more"
	}
	return noun, verb, list
}
