package main

import (
	"net/http"
	"slices"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// public lists the pages an anonymous visitor may load, by path, each with
// the forms that visitor may post there: the page's own. Admitting a path
// alone would admit every form of the tree there (docs/middlewarecode.md, "A
// page a gate lets through").
var public = map[string][]string{
	"/login":   {"gate.signIn"},
	"/welcome": {"gate.subscribe"},
}

// Gate is the root's middleware: it runs before every page, form, procedure,
// resource and code module of the tree, and makes one decision for all of
// them. A signed-in visitor passes. An anonymous one passes only for a path
// of public, compared exactly, with GET or HEAD, or with a POST of one of
// that page's forms. Anyone else gets a 303 to /login for a page they load,
// and a 401 without body for anything else: a form posted where it does not
// belong, a POST without a form, and every request of the framework's own
// that reaches a middleware (a call, a resource, a code module).
//
//templstack:middleware
func Gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forms, open := public[r.URL.Path]
		switch {
		case whoIs(r.Context()) != "":
		case open && (r.Method == http.MethodGet || r.Method == http.MethodHead || slices.Contains(forms, ui.FormName(r))):
		case r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/_templstack/"):
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		default:
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
