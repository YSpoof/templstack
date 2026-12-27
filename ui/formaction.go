package ui

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// A form's fixed action (Action): the address its submissions go to from
// every page, which alone serves them.

// actionSetting is the FormOption of Action.
type actionSetting struct{ path string }

func (actionSetting) formOption() {}

// Action sets the address the form posts to, from every page, instead of
// the page on screen: its action is path with _form (and _key for an
// instance, Form.At) appended, on the server's page, in a shard rendered
// again, on an error page and in a render in the browser alike, and the
// runtime posts there in place, its upload hooks too (Direct):
//
//	var save = ui.NewForm("persist.save", saveFn, ui.Action("/"))
//
// It is for a form shown on every page, such as a dialog of the root
// layout, the not-found page included, whose function calls cx.Stay so
// that the visitor stays where they are. In place, its errors show in the
// form on screen, and the flash, the events, the shards and the time limit
// are as for any form. Without cx.Stay or cx.Redirect the visitor goes to
// path, as a submission without JavaScript always does; such a submission
// that fails renders the page at path with status 422.
//
// A submission or an upload hook of the form is served at path's path
// alone: at any other path it gets the 404 of a form name nothing
// declares, before the form's function and its middleware's check. The
// page at path must serve the form, behind its middleware; the query of
// path is kept and not compared: Action("/?save") posts to
// /?save&_form=NAME and returns to /?save.
//
// path is a local path in its canonical spelling (escapes in upper case,
// no escaped letter, digit or -._~, no repeated slash, no . or ..
// segment, nothing a browser escapes), of printable ASCII without a
// space, a backslash, a fragment, { or }, at most 4096 bytes, not below
// /_templstack/, whose query sets none of _form, _key, _upload and _long;
// another
// path, or Action given twice, panics, naming the form. Its path is the
// page's address exactly as the tree spells it, with its final slash in a
// tree whose addresses end in one (//templstack:slash): another spelling
// answers 404, and development mode logs it.
func Action(path string) FormOption { return actionSetting{path} }

// actionOf returns the action among the options of the form name, "" for
// none, and panics, naming the form, for one actionRefused refuses or for
// two.
func actionOf(name string, opts []FormOption) string {
	var paths []string
	for _, o := range opts {
		if a, ok := o.(actionSetting); ok {
			paths = append(paths, a.path)
		}
	}
	switch len(paths) {
	case 0:
		return ""
	case 1:
	default:
		panic(fmt.Sprintf("ui: form %q: ui.Action is given %d times", name, len(paths)))
	}
	if why := actionRefused(paths[0]); why != "" {
		panic(fmt.Sprintf("ui: form %q: ui.Action(%q) %s", name, paths[0], why))
	}
	return paths[0]
}

// actionRefused returns why p can be no form's action, "" when it can.
func actionRefused(p string) string {
	if !LocalPath(p) {
		return "is no local path that starts with one /: printable ASCII without a space or a backslash, at most 4096 bytes"
	}
	if strings.Contains(p, "#") {
		return "holds a fragment, which a browser never sends"
	}
	u, err := url.Parse(p)
	if err != nil {
		return "does not parse as a URL"
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "has a query that does not parse"
	}
	path, _, _ := strings.Cut(p, "?")
	dot := func(s string) bool { return s == "." || s == ".." }
	switch {
	case u.Scheme != "" || u.Host != "" || u.User != nil:
		return "names a scheme, a host or a user"
	case strings.ContainsAny(p, "{}") || strings.ContainsAny(u.Path, "{}"):
		return "holds { or }: it is an address, not a page pattern"
	case u.EscapedPath() != path || canonicalPath(path) != path:
		return fmt.Sprintf("is not the canonical spelling of its path, which the server compares: write %q", canonicalPath(u.EscapedPath()))
	case slices.ContainsFunc(strings.Split(u.Path, "/"), dot):
		return "has a . or .. segment"
	case strings.HasPrefix(u.Path+"/", render.AssetsPath):
		return "lies below /_templstack/, the framework's files"
	case query.Has(formQuery) || query.Has(formKeyQuery) || query.Has(uploadQuery) || query.Has(render.FormLongQuery):
		return "sets _form, _key, _upload or _long in its query, which the framework writes"
	}
	return ""
}

// postedAt reports whether r, a request for the form name, f, is at an
// address f is submitted at: any, or for a form with an action its path
// alone, compared as the escaped path of r, which a route tree has made
// canonical (it redirects any other spelling first) and the action is
// written in (actionRefused). A refusal beside the action's final slash is
// logged (warnSlash).
func (f *form) postedAt(r *http.Request, name string) bool {
	if f.action == "" {
		return true
	}
	path, _, _ := strings.Cut(f.action, "?")
	if r.URL.EscapedPath() == path {
		return true
	}
	f.warnSlash(r, name, r.URL.EscapedPath())
	return false
}

// warnSlash logs, in development and once per form, a request for the form
// name, f, whose escaped path, or the one the tree redirects it to,
// address, differs from its action's path by the final slash alone: the
// tree spells the page's address as address, which the action must name.
func (f *form) warnSlash(r *http.Request, name, address string) {
	path, query, queried := strings.Cut(f.action, "?")
	if !render.Dev || address == path || strings.TrimSuffix(address, "/") != strings.TrimSuffix(path, "/") || f.slashWarned.Swap(true) {
		return
	}
	if queried {
		address += "?" + query
	}
	slog.WarnContext(r.Context(), "ui: the action of a form is not its page's address as the tree spells it, so its submissions get 404: write that one", formEndpoint.key, name, "action", f.action, "address", address)
}

// warnSlashRedirect is warnSlash for the redirect to to that the route
// tree writes for r, a submission that passed the checks at its action's
// path: the address of the page in the tree's spelling. A submission in
// place never follows it (the runtime refuses a redirect, and the form
// fails with "network"), so the server sees no second request.
func warnSlashRedirect(r *http.Request, to string) {
	f, checked := r.Context().Value(checkedKey{}).(*form)
	if u, err := url.Parse(to); checked && f.action != "" && err == nil {
		f.warnSlash(r, r.URL.Query().Get(formQuery), u.EscapedPath())
	}
}

// warnNoPage logs, in development and once per form, the submission r of a
// form with an action, which findForm admitted at the action's path, when
// that path names no page (routeNotFound): no submission of the form is
// ever served.
func warnNoPage(r *http.Request) {
	f, ok := r.Context().Value(checkedKey{}).(*form)
	if !render.Dev || !ok || f.action == "" || f.noPageWarned.Swap(true) {
		return
	}
	slog.WarnContext(r.Context(), "ui: the action of a form names no page, so its submissions get 404: give ui.Action the address of a page that serves the form", formEndpoint.key, r.URL.Query().Get(formQuery), "action", f.action)
}

func init() {
	render.FormFixedAction = func(name string) string {
		if f := lookupForm(name); f != nil {
			return f.action
		}
		return ""
	}
}
