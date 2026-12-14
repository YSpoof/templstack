package main

import (
	_ "embed"
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// worker is the application's own service worker, the one JavaScript file
// it holds. templstack dev rebuilds when it changes.
//
//go:embed serviceWorker.js
var worker string

// app is the generated handler with that worker, which precaches the icon.
func app() http.Handler {
	return ServiceWorker(Handler(), ui.Worker{Source: worker, PublicFiles: []string{"/icon"}})
}
