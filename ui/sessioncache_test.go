package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// An answer other than a page whose request read the session carries
// Cache-Control: private, no-store unless it set its own: an endpoint's
// JSON and a middleware's own refusal. One that did not read the session
// gets none.
func TestSessionReadKeepsAnswersPrivate(t *testing.T) {
	endpoint := func(read bool, cache string) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw, r = install(rw, r)
			if read {
				_ = Session(r.Context())
			}
			if cache != "" {
				rw.Header().Set("Cache-Control", cache)
			}
			rw.Header().Set("Content-Type", "application/json")
			_, _ = rw.Write([]byte(`{"name":"ana"}`))
		})
	}
	refuse := registerChain(nil, "example.com/cache/refuse", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			_ = Session(r.Context())
			http.Error(rw, "forbidden", http.StatusForbidden)
		})
	})
	middleware := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		behind(refuse, http.NotFoundHandler()).ServeHTTP(rw, r)
	})
	for what, c := range map[string]struct {
		h    http.Handler
		want string
	}{
		"endpoint":                {endpoint(true, ""), "private, no-store"},
		"endpoint, own value":     {endpoint(true, "no-cache"), "no-cache"},
		"endpoint, no session":    {endpoint(false, ""), ""},
		"middleware's own answer": {middleware, "private, no-store"},
	} {
		rw := httptest.NewRecorder()
		c.h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/api/me", nil))
		if got := rw.Header().Get("Cache-Control"); got != c.want {
			t.Errorf("%s: Cache-Control %q, want %q", what, got, c.want)
		}
	}
}
