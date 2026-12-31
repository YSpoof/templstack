//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/examples/own_session/members"
	"github.com/yspoof/templstack/internal/differ"
)

// visitor signs ann in, as the plain handler login does, which is no part
// of the tree, and returns the session's cookie.
func visitor(http.Handler) (string, error) {
	w := httptest.NewRecorder()
	members.SignIn(w, httptest.NewRequest(http.MethodPost, "/login", nil), "ann")
	c := w.Result().Cookies()[0]
	return c.Name + "=" + c.Value, nil
}

// TestDifferOwnSession: every page of the tree whose view navigates looks
// the same after a server navigation and after one the browser renders, and
// after one interaction (internal/differ), for a visitor who is signed in.
// /signedout is csr=false: it has no view.
func TestDifferOwnSession(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "own_session",
		Handler: Handler,
		Visitor: visitor,
		Pages:   differ.Patterns("/login", "/{$}"),
	})
}
