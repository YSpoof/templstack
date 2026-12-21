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

// visitor signs ada in through the sign-in form, as the page posts it
// without JavaScript, and returns the session cookie it set. The request
// names the host 127.0.0.1: the differ serves in development mode, which
// answers local hosts only.
func visitor(tree http.Handler) (string, error) {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/login?_form=gate.signIn", strings.NewReader("Name=ada&Password=secret"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	tree.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if w.Code == http.StatusSeeOther && strings.HasSuffix(c.Name, "session") {
			return c.Name + "=" + c.Value, nil
		}
	}
	return "", fmt.Errorf("sign in: %d %q, Set-Cookie %q", w.Code, w.Body, w.Header().Values("Set-Cookie"))
}

// TestDifferGate: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ), for a visitor who is signed in: the
// gate sends anyone else to /login. /login is csr=false: it has no view.
func TestDifferGate(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "gate",
		Handler: Handler,
		Visitor: visitor,
		Pages:   differ.Patterns("/welcome", "/{$}"),
	})
}
