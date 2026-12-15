package handlertest_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realui"
	"github.com/yspoof/templstack/ui"
)

// TestServiceWorkerSpellings: the service worker wrapper serves the worker
// and its build module under their plain spelling only; another spelling
// goes on to the tree's handler, which redirects it to the canonical one or
// answers its not-found page, as Serves says.
func TestServiceWorkerSpellings(t *testing.T) {
	h := realui.ServiceWorker(realui.Handler(), ui.Worker{})
	for _, c := range []struct {
		target, location string
		status           int
		serves           bool
	}{
		{"/_templstack/serviceWorker.js", "", 200, true},
		{"/_templstack/serviceWorkerBuild.js", "", 200, true},
		{"/%5Ftemplstack/serviceWorker.js", "/_templstack/serviceWorker.js", 307, true},
		{"/_templstack/%73erviceWorkerBuild.js", "/_templstack/serviceWorkerBuild.js", 307, true},
		// One segment: the value of the root page /{id}, which is no int,
		// so the page's own 404.
		{"/_templstack%2FserviceWorker.js", "", 404, true},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", c.target, nil))
		if rec.Code != c.status || rec.Header().Get("Location") != c.location {
			t.Errorf("GET %s: %d, Location %q; want %d %q", c.target, rec.Code, rec.Header().Get("Location"), c.status, c.location)
		}
		if c.status == 404 && strings.Contains(rec.Body.String(), "templstack build") {
			t.Errorf("GET %s: the worker served under another spelling", c.target)
		}
		if got := realui.Serves(httptest.NewRequest("GET", c.target, nil)); got != c.serves {
			t.Errorf("GET %s: Serves %v, want %v", c.target, got, c.serves)
		}
	}
}
