package main

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// app is the generated handler with the built-in service worker, which
// precaches the icon and the manifest with the framework's files.
func app() http.Handler {
	return ServiceWorker(Handler(), ui.Worker{PublicFiles: []string{"/icon", "/manifest"}})
}
