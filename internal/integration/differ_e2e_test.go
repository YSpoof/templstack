//go:build e2e

package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// differVisitor signs grace in, who leads the staff and so may enter
// /staff/admin too, through the sign-in form, as the page posts
// it without JavaScript, and returns the session cookie it set. The request
// names the host 127.0.0.1: the differ serves in development mode, which
// answers local hosts only.
func differVisitor(tree http.Handler) (string, error) {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/signin?_form=integration.signIn", strings.NewReader(signInBody("grace", password, "/account")))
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

// TestDifferIntegration: every page of the application whose view navigates
// (templstack generate -explain internal/integration says "SSR+CSR"; the
// other half is marked //templstack:server) looks the same after a server
// navigation and after one the browser renders, and after one interaction
// (internal/differ), under the application's content security policy and
// for a visitor who is signed in and leads the staff: the pages under
// /account and /admin send anyone else away, and /staff/admin fails for
// anyone else.
func TestDifferIntegration(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "integration",
		Handler: app,
		Visitor: differVisitor,
		Pages: differ.Patterns("/account", "/account/settings", "/admin", "/counter", "/loading", "/notes/edit",
			"/search", "/searching", "/staff/admin", "/stream", "/styled", "/todos"),
	})
}
