package main

import (
	"io"
	"net/http"
)

// Icon answers GET /icon with the application's icon, which the worker
// precaches.
//
//templstack:handler GET
func Icon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="28" fill="#16a34a"/></svg>`)
}
