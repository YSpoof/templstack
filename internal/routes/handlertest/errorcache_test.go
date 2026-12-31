package handlertest_test

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realhandler"
)

// The framework's error answers are never stored, whatever Cache-Control was
// set before: a handler around the tree sets "private, max-age=5" before
// the 405 of a route and before the plain answer of a path that names
// nothing, a handler's bad value and a guard's refusal asked with no HTML;
// each carries one no-store in its place. The 405 keeps its Allow.
func TestErrorAnswersAreNeverStored(t *testing.T) {
	chain := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, max-age=5")
		realhandler.Handler().ServeHTTP(w, r)
	})
	for _, c := range []struct {
		name, method, target string
		status               int
		pairs                []string
	}{
		{"405 of a handler that lists its methods", http.MethodPost, "/open/ping", http.StatusMethodNotAllowed, nil},
		{"405 of a page", http.MethodPut, "/", http.StatusMethodNotAllowed, nil},
		{"405 of an endpoint of every method", http.MethodPut, "/open/items/x1", http.StatusMethodNotAllowed, nil},
		{"plain 404 of a path that names nothing", http.MethodGet, "/open/nothing", http.StatusNotFound, nil},
		{"plain 404 behind admin", http.MethodGet, "/admin/nothing", http.StatusNotFound, nil},
		{"plain 404 of a bad value", http.MethodGet, "/open/files/%2E%2E", http.StatusNotFound, nil},
		{"plain 404 of a guard's refusal", http.MethodGet, "/admin/files/a", http.StatusNotFound, []string{"X-Refuse", "admin"}},
	} {
		s, _, header := badValueSend(chain, c.method, c.target, "*/*", c.pairs...)
		if s != c.status {
			t.Errorf("%s: %d, want %d", c.name, s, c.status)
		}
		if got := header.Values("Cache-Control"); len(got) != 1 || got[0] != "no-store" {
			t.Errorf("%s: Cache-Control %q, want only no-store", c.name, got)
		}
		if c.status == http.StatusMethodNotAllowed && header.Get("Allow") == "" {
			t.Errorf("%s: no Allow: %v", c.name, header)
		}
	}
}
