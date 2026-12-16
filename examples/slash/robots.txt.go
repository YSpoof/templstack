package main

import (
	"io"
	"net/http"
)

// Robots answers /robots.txt: a file-like address, whose last segment holds
// a dot, keeps its one form without a slash.
//
//templstack:handler GET
func Robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
}
