package handlertest_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realui"
)

// In development mode the generated handler serves only local names, for
// every path: a page of another site under a name of its own that resolves
// to the development server (DNS rebinding) reaches neither the
// application's endpoints nor the framework's files.
func TestDevModeRefusesOtherHostsEverywhere(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	h := realui.Handler()
	for _, c := range []struct{ method, path string }{
		{"POST", "/hook"}, {"GET", "/_templstack/exprs.js"}, {"GET", "/"},
	} {
		for host, served := range map[string]bool{"localhost:8080": true, "evil.example": false} {
			r := httptest.NewRequest(c.method, c.path, nil)
			r.Host = host
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			refused := rec.Code == http.StatusForbidden && strings.Contains(rec.Body.String(), "TEMPLSTACK_DEV_HOSTS")
			if refused == served {
				t.Errorf("%s %s for host %q: %d %q", c.method, c.path, host, rec.Code, rec.Body)
			}
		}
	}
}
