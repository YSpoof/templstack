package main

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// Everyone names one visitor for every request. The example has no
// accounts: nothing its layouts show belongs to one visitor. Only a page
// that names its visitor has its frame leave out what the browser keeps
// current, the live shard's content and the live state's value
// (docs/layouts.md); an application with accounts names the session.
//
//templstack:middleware
func Everyone(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ui.SnapshotVisitor(r.Context(), "everyone")
		next.ServeHTTP(w, r)
	})
}
