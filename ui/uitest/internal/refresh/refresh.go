// Package refresh is a route tree for the tests of cross-site requests:
// the middleware of its root refreshes a session token, as an
// application's does, and the middleware of guarded answers an anonymous
// visitor, one without the cookie user, as a path that names no page.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/refresh
package refresh

import (
	"net/http"
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// Runs counts the runs of Refresh, and Ran those of the root's endpoints.
var Runs, Ran atomic.Int64

// Refresh is the root's middleware: it counts each request and, for one
// with the cookie refresh, spends that token and sets a new one; it sets
// the Cache-Control that X-Middleware-Cache names.
//
//templstack:middleware
func Refresh(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Runs.Add(1)
		if v := r.Header.Get("X-Middleware-Cache"); v != "" {
			w.Header().Set("Cache-Control", v)
		}
		if _, err := r.Cookie("refresh"); err == nil {
			http.SetCookie(w, &http.Cookie{Name: "refresh", Value: "renewed", Path: "/"})
		}
		next.ServeHTTP(w, r)
	})
}

// Note is the form of the page Home.
var Note = ui.NewForm("refresh.note", func(cx *ui.Cx, in struct{ Text string }) error { return nil })
