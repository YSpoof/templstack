package web_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

// A fixture at package level of an external test package runs as web_test,
// which is not below the root: it belongs to no tree.
var fixtureExternal = ui.NewProc0("fixtureExternal.echo", func(*ui.Cx) string { return "echo" })

func TestFixtureInAnExternalTestPackage(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixtureExternal.echo", strings.NewReader("[]"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	rw := httptest.NewRecorder()
	web.Handler().ServeHTTP(rw, r)
	if rw.Code != 404 {
		t.Errorf("fixtureExternal.echo: %d %q, want 404", rw.Code, rw.Body)
	}
}
