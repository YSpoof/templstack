//go:build e2e

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// visitor signs ada in through the sign-in procedure, as the page's button
// calls it, and returns the session cookie it set. The request names the
// host 127.0.0.1: the differ serves in development mode, which answers
// local hosts only.
func visitor(tree http.Handler) (string, error) {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/_templstack/call/sessions.signIn", strings.NewReader(`["ada","secret","/"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	w := httptest.NewRecorder()
	tree.ServeHTTP(w, r)
	cookies := w.Result().Cookies()
	if w.Code != http.StatusNoContent || len(cookies) != 1 {
		return "", fmt.Errorf("sign in: %d %q, Set-Cookie %q", w.Code, w.Body, w.Header().Values("Set-Cookie"))
	}
	return cookies[0].Name + "=" + cookies[0].Value, nil
}

// TestDifferSessions: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ), for a visitor who is signed in.
func TestDifferSessions(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "sessions",
		Handler: Handler,
		Visitor: visitor,
		Pages: []differ.Page{
			{Pattern: "/signin"},
			{Pattern: "/{$}"},
		},
	})
}

// TestDifferSessionsAnonymous: the same for a visitor who is not signed in,
// whom / redirects to the sign-in page: the scout starts there.
func TestDifferSessionsAnonymous(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "sessions/anonymous",
		Handler: Handler,
		Start:   "/signin",
		Pages: []differ.Page{
			{Pattern: "/signin"},
			{Pattern: "/{$}"},
		},
	})
}
