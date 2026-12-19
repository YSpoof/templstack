// Package kit holds the middleware the directories of hidden share.
package kit

import (
	"bytes"
	"io"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// seen records what the middleware of each directory saw of the last
// request it handed on.
var seen sync.Map

// Seen returns the method, pattern and path value name the middleware of
// dir saw of the last request it handed on, and forgets them.
func Seen(dir, name string) (method, pattern, value string) {
	v, ok := seen.LoadAndDelete(dir)
	if !ok {
		return "", "", ""
	}
	r := v.(*http.Request)
	return r.Method, r.Pattern, r.PathValue(name)
}

// Read is how many bytes a guard read of the last body it read whole, -1
// when the read failed.
var Read atomic.Int64

// Guard is the middleware of the directory dir: it answers a visitor
// without the cookie user as a path that names no page, ui.ErrorPage with
// 404, or as X-Guard says: redirect, a 303 to /login; 401, http.Error with
// 401. It records each request it hands on; with X-Read-Body, it reads
// the body whole first, as a middleware that checks a signature does, and
// hands on what it read.
func Guard(dir string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("user"); err != nil {
			switch r.Header.Get("X-Guard") {
			case "redirect":
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			case "401":
				http.Error(w, "401 unauthorized", http.StatusUnauthorized)
			default:
				ui.ErrorPage(w, r, http.StatusNotFound)
			}
			return
		}
		if r.Header.Get("X-Read-Body") != "" {
			b, err := io.ReadAll(r.Body)
			Read.Store(int64(len(b)))
			if err != nil {
				Read.Store(-1)
			}
			r.Body = io.NopCloser(bytes.NewReader(b))
		}
		seen.Store(dir, r)
		next.ServeHTTP(w, r)
	})
}

// Pass is the middleware of the directory dir that refuses nobody: it
// records each request.
func Pass(dir string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.Store(dir, r)
		next.ServeHTTP(w, r)
	})
}
