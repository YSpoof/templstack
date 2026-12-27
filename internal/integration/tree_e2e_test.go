//go:build e2e

package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/listeners/lan"
	"github.com/yspoof/templstack/examples/listeners/web"
	"github.com/yspoof/templstack/internal/render"
)

// Two route trees of one program (examples/listeners), each served by its
// own handler.

func TestTreeSecondHandlerInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, lan.Handler(), d, "/p/demo", "treeLan"), map[string]any{
			"answer":     "Opened demo.",
			"callStatus": float64(200),
		}, true)
	})
}

func TestTreeLinkToAnotherTreeInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, web.Handler(), d, "/", "treeWeb"), map[string]any{
			"pages":           []any{"/"},
			"otherPrefetched": float64(0),
			"ownPrefetched":   float64(1),
			"otherTreeStatus": float64(404),
			"hello":           "Hello from the site.",
		}, true)
	})
}

// Cookies ignore the port: in development mode, a session started through
// web.Handler() on localhost:A is read by lan.Handler() on localhost:B.
func TestTreeSessionAcrossPortsInTheBrowser(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	// The development event stream stays open, which holds the virtual time
	// of headless Chrome: a 204 ends it, and the runtime does not reconnect.
	quiet := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/_templstack/dev/events" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			h.ServeHTTP(w, r)
		})
	}
	b := httptest.NewServer(quiet(withScripts(lan.Handler(), "/p/demo", []string{"treeSessionRead"}, false)))
	defer b.Close()
	a := httptest.NewServer(quiet(withScripts(web.Handler(), "/", []string{"treeSession"}, false)))
	defer a.Close()
	local := func(s *httptest.Server) string { return strings.Replace(s.URL, "127.0.0.1", "localhost", 1) }
	seen := runChrome(t, local(a)+"/?lan="+local(b))
	// failure is what a driver threw (drivers/run.js): absent.
	compareSeen(t, seen, map[string]any{"started": true, "session": "A session is here.", "ready": true, "failure": nil, "consoleErrors": []any{}, "violations": []any{}}, false)
}
