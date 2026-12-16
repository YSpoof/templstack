// Package api holds an endpoint, which a slash tree answers at its address
// with and without the final slash.
package api

import (
	"io"
	"net/http"
)

// Hello answers /api/hello and /api/hello/ alike.
//
//templstack:handler GET
func Hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "hello from "+r.URL.Path+"\n")
}
