package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Reads of the components a page renders (pagereads.go): a component of
// the module, of the page's package or another, rendered at page level
// (not in a branch, a row, children or a function literal), whose own
// reads are known before rendering by the rules a page's are, its
// parameters standing for the page's captures, adds its reads to the
// page's reads export at its place in render order:
//
//	(c0, $q) => {
//	return [...((v_Viewer, v_id, $q) => {
//	return [[v_Viewer, [v_id]]];
//	})(1, c0, $q)];
//	}
//
// The form of each component keeps its reads as such a function of its
// hidden handles, its parameters and the URL's query (componentReads),
// built where the component's package is generated (readsOfForm): only
// strings cross from one package to another. A caller passes the capture of each handle
// (a page's number, a form's own hidden parameter), the JavaScript of each
// argument a read uses (undefined for another) and $q; a component
// rendered by a component's top level adds its reads to that component's
// the same way. Anything else a component that reads does (rendered in a
// branch, passed on as a value, reading in a branch of its own) keeps the
// page's navigation through the server, saying why.

// The reasons of a page whose components' reads only rendering finds.
const (
	navComponent      = "renders %s, which %s"
	navComponentValue = "passes %s, which reads %s, to another component as a value, which renders it where and as often as it chooses"
	navVariadic       = "reads %s with the variadic parameter of %s, whose arguments the browser cannot list"
)

// componentReads is what the form of a component tells its callers of its
// reads: why they are not known before rendering and where, or the
// JavaScript of the function that lists them, fn, "" for none, which
// parameters it uses, the name of the first resource it reads (for the
// callers' reasons), and the reads whose results hold fields the
// component never reads (publishedFields).
type componentReads struct {
	why, at  string
	fn       string
	params   []bool
	variadic bool
	first    string
	unread   []unreadRead
}

// unreadRead is a read of a component that a view lists, the resource as
// written, its place, and the fields of its result that the component
// reads nowhere.
type unreadRead struct {
	name, at string
	fields   []string
}

// reads reports whether the component reads a resource while rendering,
// or may.
func (cr *componentReads) reads() bool { return cr != nil && (cr.why != "" || cr.fn != "") }

// readsOfForm returns the reads of the form bb built of the component
// function fd, for a page's view.
func (bb *blockBuilder) readsOfForm(fd *ast.FuncDecl) *componentReads {
	info := bb.r.pkg.Info
	a := newReadArgs(bb, fd)
	body, n, why, at := a.list(fd)
	cr := &componentReads{why: why, at: at, variadic: fd.Type.Params.NumFields() > 0 && isVariadic(fd), first: a.first, unread: a.unread}
	if why != "" || n == 0 {
		cr.unread = nil
		return cr
	}
	names := bb.hiddenParams(bb.form)
	for _, id := range paramsOf(fd) {
		obj := info.Defs[id]
		names = append(names, bb.locals[obj])
		cr.params = append(cr.params, a.used[obj])
	}
	cr.fn = "(" + strings.Join(append(names, "$q"), ", ") + ") => {\n" + body + "}"
	return cr
}

// isVariadic reports whether the function fd takes a variadic parameter.
func isVariadic(fd *ast.FuncDecl) bool {
	last := fd.Type.Params.List[len(fd.Type.Params.List)-1]
	_, ok := last.Type.(*ast.Ellipsis)
	return ok
}

// newReadArgs returns the readArgs of the function fd whose view or form
// bb built.
func newReadArgs(bb *blockBuilder, fd *ast.FuncDecl) *readArgs {
	info := bb.r.pkg.Info
	a := &readArgs{bb: bb, fd: fd, decls: pageDecls(info, fd, bb.r.written()), params: map[types.Object]bool{}, needed: map[types.Object]bool{}, used: map[types.Object]bool{}}
	for _, id := range paramsOf(fd) {
		a.params[info.Defs[id]] = true
	}
	return a
}

// list returns the body of the reads function of fd: the declarations its
// entries need and its return, and the number of entries; or why its reads
// are not known before rendering, and where.
func (a *readArgs) list(fd *ast.FuncDecl) (body string, n int, why, at string) {
	bb := a.bb
	info := bb.r.pkg.Info
	found, passed := findReads(info, fd)
	first := token.NoPos
	if passed != nil {
		first, why, at = passed.Pos(), fmt.Sprintf(navHandle, types.ExprString(passed)), bb.r.where(passed.Pos())
	}
	forms := make([]*componentForm, len(found))
	covered := map[string]bool{}
	for i, read := range found {
		w, place := read.why, bb.r.where(read.call.Pos())
		if read.rendered || read.value {
			forms[i] = bb.r.renderedForm(read.call)
			f := forms[i]
			if f == nil || f.pageReads == nil {
				continue
			}
			cr, name := f.pageReads, types.ExprString(read.call.Fun)
			if cr.reads() {
				a.firstRead(cr.first)
			}
			switch {
			case !cr.reads():
				covered[f.name] = true
				continue
			case read.value:
				w = fmt.Sprintf(navComponentValue, name, cr.first)
			case w != "":
				w = fmt.Sprintf(w, cr.first+" through "+name)
			case cr.why != "":
				w, place = fmt.Sprintf(navComponent, name, cr.why), cr.at
			default:
				covered[f.name] = true
				continue
			}
		} else {
			a.firstRead(readName(read.call))
			if w != "" {
				w = fmt.Sprintf(w, readName(read.call))
			}
		}
		// A handle the function passes on is named first: what a component
		// does with it follows from it.
		if w != "" && (first == token.NoPos || read.call.Pos() < first && (passed == nil || !read.rendered && !read.value)) {
			first, why, at = read.call.Pos(), w, place
		}
	}
	if why != "" {
		return "", 0, why, at
	}
	for _, name := range slices.Sorted(maps.Keys(bb.readForms)) {
		if r := bb.readForms[name]; !covered[name] {
			return "", 0, fmt.Sprintf(navFormResource, r.handle), r.at
		}
	}
	var entries []string
	for i, read := range found {
		var e string
		switch {
		case read.value:
			continue
		case read.rendered:
			if forms[i] == nil || !forms[i].pageReads.reads() {
				continue
			}
			e, why = a.rendered(read.call, forms[i])
		default:
			e, why = a.entry(read.call)
			if bb.form != nil {
				a.ownUnread(read.call)
			}
		}
		if why != "" {
			return "", 0, why, bb.r.where(read.call.Pos())
		}
		entries = append(entries, e)
	}
	lines, why := a.locals()
	if why != "" {
		return "", 0, why, ""
	}
	return lines + "return [" + strings.Join(entries, ", ") + "];\n", len(entries), "", ""
}

// firstRead records name as the first resource read when none is.
func (a *readArgs) firstRead(name string) {
	if a.first == "" {
		a.first = name
	}
}

// rendered returns the entries of the component f, rendered by call where
// its reads are known before rendering: its reads function applied to the
// captures of its handles, the arguments it uses and $q, spread; or why an
// argument is not known before rendering.
func (a *readArgs) rendered(call *ast.CallExpr, f *componentForm) (string, string) {
	cr := f.pageReads
	name := cr.first + " through " + types.ExprString(call.Fun)
	a.unread = append(a.unread, cr.unread...)
	var args []string
	for _, h := range f.handles {
		v, _ := a.bb.r.handleVar(h)
		ref, ok := a.handleRef(v)
		if !ok {
			return "", navDefect
		}
		args = append(args, ref)
	}
	for i, uses := range cr.params {
		switch {
		case !uses:
			args = append(args, "undefined")
			continue
		case cr.variadic && i == len(cr.params)-1, i >= len(call.Args):
			return "", fmt.Sprintf(navVariadic, cr.first, types.ExprString(call.Fun))
		}
		js, why := a.argument(name, call.Args[i])
		if why != "" {
			return "", why
		}
		args = append(args, js)
	}
	return "...(" + cr.fn + ")(" + strings.Join(append(args, "$q"), ", ") + ")", ""
}

// ownUnread records the read call of a component when its result holds
// fields the component never reads, in its function or in the functions
// of the package it calls: once a view lists the read, they reach the
// browser on a navigation (publishedFields).
func (a *readArgs) ownUnread(call *ast.CallExpr) {
	r := a.bb.r
	if a.uses == nil {
		a.uses = r.readFieldUses(a.fd)
	}
	if fields := a.uses.unread(r.pkg.Info.TypeOf(call)); len(fields) > 0 {
		a.unread = append(a.unread, unreadRead{readName(call), r.where(call.Pos()), fields})
	}
}

// handleRef returns the JavaScript of the capture of the resource handle
// v: in a page's view, its number among the view's captures; in a
// component's form, its hidden parameter.
func (a *readArgs) handleRef(v *types.Var) (string, bool) {
	if a.bb.form != nil {
		name, ok := a.bb.locals[v]
		return name, ok
	}
	k, ok := a.bb.byKey[captureKey{v, ""}]
	return strconv.Itoa(k), ok
}

// renderedForm returns the form, for a view, of the component of the
// module that call calls, or nil.
func (r *rewriter) renderedForm(call *ast.CallExpr) *componentForm {
	fun, _, _ := genericFun(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if owner, h := r.owner(f); h != nil {
			return owner.formOf(formKey{owner.qualified(templateName(h)), true}, h, componentBody(owner, h), nil)
		}
	case *ast.SelectorExpr:
		if fn, ok := r.pkg.Info.Uses[f.Sel].(*types.Func); ok && r.pkg.Info.Selections[f] == nil && fn.Pkg() != r.pkg.Types {
			form, _ := r.foreignForm(fn, fn.Name(), "", true, call)
			return form
		}
	}
	return nil
}

// isModuleComponentCall reports whether call calls a function, not a method, that
// returns a component, of none of the framework's packages that make
// components (ui, templ, rx, on): a component of the module, or a Go
// function renderedForm does not know.
func isModuleComponentCall(info *types.Info, call *ast.CallExpr) bool {
	if !isNamed(info.TypeOf(call), templPath, "Component") {
		return false
	}
	fun, _, _ := genericFun(call.Fun)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok && info.Selections[sel] != nil {
		return false
	}
	fn := funcOf(info, call)
	return fn != nil && fn.Pkg() != nil && !slices.Contains([]string{uiPath, templPath, rxPath, onPath}, fn.Pkg().Path())
}

// renderedCall returns the component call whose Render call is: templ's
// Component(args).Render(ctx, buffer) for @Component(args).
func renderedCall(info *types.Info, call *ast.CallExpr) *ast.CallExpr {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Render" {
		return nil
	}
	inner, ok := ast.Unparen(sel.X).(*ast.CallExpr)
	if !ok || !isModuleComponentCall(info, inner) {
		return nil
	}
	return inner
}

// component records call when it renders or makes a component, and
// reports whether it did; the arguments of a rendered call are walked
// first, as they are evaluated before it renders.
func (w readWalk) component(call *ast.CallExpr) bool {
	if inner := renderedCall(w.info, call); inner != nil {
		for _, arg := range inner.Args {
			w.walk(arg)
		}
		for _, arg := range call.Args {
			w.walk(arg)
		}
		*w.reads = append(*w.reads, pageRead{call: inner, why: w.why, rendered: true})
		return true
	}
	if isModuleComponentCall(w.info, call) {
		*w.reads = append(*w.reads, pageRead{call: call, why: w.why, value: true})
		for _, arg := range call.Args {
			w.walk(arg)
		}
		return true
	}
	return false
}
