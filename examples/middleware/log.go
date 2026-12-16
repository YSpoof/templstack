package main

import (
	"log/slog"
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// LogRequests is the root's middleware: it runs before every page, every
// procedure call and shard request, and every fetch of a section's code, as
// a logger at the root of an application does. It refuses no one, so it is
// marked publiccode: the code of the root's pages stays in the public
// exprs.js, and a document load of / fetches no code module; /admin's code
// is still its own module, behind LogRequests and RequireUser.
//
//templstack:middleware publiccode
func LogRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("request", "method", r.Method, "path", r.URL.Path, "code", ui.CodeRequest(r))
		next.ServeHTTP(w, r)
	})
}
