package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// A fixture at package level in a test file of the package itself belongs
// to the package's tree.
var fixtureEcho = ui.NewProc0("fixture.echo", func(*ui.Cx) string { return "echo" })

func TestFixtureInThePackagesOwnTestFile(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.echo", strings.NewReader("[]"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	rw := httptest.NewRecorder()
	Handler().ServeHTTP(rw, r)
	if rw.Code != 200 {
		t.Errorf("fixture.echo: %d %q, want 200", rw.Code, rw.Body)
	}
}
