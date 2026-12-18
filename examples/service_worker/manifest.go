package main

import (
	"io"
	"net/http"
)

// Manifest answers GET /manifest with the web manifest, which the page's
// ui.Head links with <link rel="manifest">: the name and icon a browser
// shows when the site is installed.
//
//templstack:handler GET
func Manifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json")
	io.WriteString(w, `{"name": "Service worker", "short_name": "Worker", "start_url": "/", "display": "standalone",
 "icons": [{"src": "/icon", "sizes": "any", "type": "image/svg+xml"}]}
`)
}
