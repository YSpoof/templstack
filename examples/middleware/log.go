package main

import (
	"log/slog"
	"net/http"
)

// LogRequests is the root's middleware: it runs before every page, every
// procedure call and shard request, and every fetch of a section's code, as
// a logger at the root of an application does. With middleware at the root
// every package of the tree is behind some: exprs.js holds none of the
// example's code, and each page loads the root's code module.
//
//templstack:middleware
func LogRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
