package main

import (
	"io"
	"net/http"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// app serves what the route tree serves and hands the rest to old, the
// interface of an application being ported, which routes by raw path. A GET
// or HEAD of a path that neither has, in its canonical spelling, gets the
// tree's error page behind the tree's middleware; any other spelling goes to
// old, so the tree's redirect never answers for one of old's paths.
func app(old http.Handler) http.Handler {
	tree := Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.EscapedPath()
		switch {
		case Serves(r):
			tree.ServeHTTP(w, r)
		case !oldServes(p) && (r.Method == http.MethodGet || r.Method == http.MethodHead) && ui.CanonicalPath(r) == p:
			tree.ServeHTTP(w, r)
		default:
			old.ServeHTTP(w, r)
		}
	})
}

// oldServes reports whether the old interface has the raw path p.
func oldServes(p string) bool { return p == "/reports" || strings.HasPrefix(p, "/reports/") }

// oldInterface stands for the interface that is not ported yet. Its answer
// repeats the request's path, which the visitor wrote: it names its type as
// plain text, so no browser reads it as HTML, whatever the path holds.
func oldInterface(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "the old interface answers "+r.URL.Path)
}
