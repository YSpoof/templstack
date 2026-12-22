package handlertest_test

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realhandler"
)

// The chain's own Cache-Control is kept on the answers that are never
// stored by default: a middleware around the tree sets
// "private, max-age=5" before the 405 of a route and before the plain
// answer of a path that names nothing, a handler's bad value and a guard's
// refusal asked with no HTML; the header stays as set, with no no-store
// added or appended. The 405 keeps its Allow.
func TestChainCacheControlIsKeptOnErrorAnswers(t *testing.T) {
	const set = "private, max-age=5"
	chain := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", set)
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
		if got := header.Values("Cache-Control"); len(got) != 1 || got[0] != set {
			t.Errorf("%s: Cache-Control %q, want only %q", c.name, got, set)
		}
		if c.status == http.StatusMethodNotAllowed && header.Get("Allow") == "" {
			t.Errorf("%s: no Allow: %v", c.name, header)
		}
	}
}
