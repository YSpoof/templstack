package main

import (
	"io"
	"net/http"
)

// app serves what the route tree serves and hands every other request to
// old, the interface of an application being ported, which routes by raw path.
func app(old http.Handler) http.Handler {
	tree := Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if Serves(r) {
			tree.ServeHTTP(w, r)
		} else {
			old.ServeHTTP(w, r)
		}
	})
}

// oldInterface stands for the interface that is not ported yet.
func oldInterface(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "the old interface answers "+r.URL.Path)
}
