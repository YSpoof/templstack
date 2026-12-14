package main

import (
	"io"
	"net/http"
)

// Icon answers GET /icon with the application's icon, which the manifest
// names and the worker precaches.
//
//templstack:handler GET
func Icon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="12" fill="#2563eb"/><path d="M20 34l8 8 16-20" stroke="#fff" stroke-width="6" fill="none"/></svg>`)
}
