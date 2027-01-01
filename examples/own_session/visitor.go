package main

import (
	"net/http"

	"github.com/yspoof/templstack/examples/own_session/members"
	"github.com/yspoof/templstack/ui"
)

// Visitor names the visitor of every page, the public ones included, by the
// session: the framework does it for its own session only. What a page keeps
// of a visitor, a layout on screen or a snapshot, then never reaches the
// next, and a page left open acts only for the visitor it was rendered for:
// its procedures are refused once another one is signed in. It refuses no one
// itself, so the code of the public pages stays public.
//
//templstack:middleware publiccode
func Visitor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ui.SnapshotVisitor(r.Context(), members.VisitorOf(r))
		next.ServeHTTP(w, r)
	})
}
