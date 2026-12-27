package ui

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// withViewGuard puts the view key, registered, behind the chain of mw alone
// for the rest of the test.
func withViewGuard(t *testing.T, key string, mw func(http.Handler) http.Handler) {
	t.Helper()
	// The view's name follows its group: the names are read again, also
	// once the guard is taken back.
	t.Cleanup(func() { chainsVersion.Add(1) })
	withGuard(t, viewKind, key, &link.Middleware{Package: "test " + key, Own: []func(http.Handler) http.Handler{mw}})
	chainsVersion.Add(1)
}

// Security: the address of a code module or a guarded view ends in .js,
// which a shared cache may keep by its name alone, whatever the visitor's
// cookies. An answer its chain writes itself (a redirect to the sign-in
// page, a refusal, nothing at all, also flushed before anything is
// written) is one visitor's: stored, it would be
// what the cache answers the visitors the chain lets through, whose page
// then loads no module. So it carries Cache-Control: no-store unless the
// chain set a Cache-Control of its own, which stays; the module itself is
// private and revalidated as before, and the writer the chain sees still
// is an http.Flusher and an http.Hijacker, as the one underneath.
func TestModuleRefusalOfTheChainIsNeverStored(t *testing.T) {
	setDev(t, true)
	withViewGuard(t, viewIndex, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			switch r.Header.Get("X-Test") {
			case "redirect":
				http.Redirect(rw, r, "/sign-in", http.StatusFound)
			case "forbid":
				http.Error(rw, "403 forbidden", http.StatusForbidden)
			case "own":
				rw.Header().Set("Cache-Control", "private, max-age=5")
				http.Error(rw, "401 unauthorized", http.StatusUnauthorized)
			case "silent":
			case "flush":
				// The header leaves before any WriteHeader or Write.
				_ = http.NewResponseController(rw).Flush()
			case "asserts":
				// What the writer underneath offers, a chain may assert.
				_, flusher := rw.(http.Flusher)
				_, hijacker := rw.(http.Hijacker)
				if !flusher || !hijacker {
					http.Error(rw, "500 the writer lost an interface", http.StatusInternalServerError)
					return
				}
				next.ServeHTTP(rw, r)
			default:
				next.ServeHTTP(rw, r)
			}
		})
	})
	name := viewName(viewIndex)
	for _, c := range []struct {
		refusal string
		status  int
		cache   string
	}{
		{"redirect", http.StatusFound, "no-store"},
		{"forbid", http.StatusForbidden, "no-store"},
		{"own", http.StatusUnauthorized, "private, max-age=5"},
		{"silent", http.StatusOK, "no-store"},
		{"flush", http.StatusOK, "no-store"},
		{"asserts", http.StatusOK, "private, no-cache"},
		{"", http.StatusOK, "private, no-cache"},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rw := getView(method, name, func(r *http.Request) {
				r.Host = "localhost"
				r.Header.Set("X-Test", c.refusal)
			})
			if got := rw.Result().Header.Values("Cache-Control"); rw.Code != c.status || len(got) != 1 || got[0] != c.cache {
				t.Errorf("%s %q: %d, Cache-Control %q, want %d %q", method, c.refusal, rw.Code, got, c.status, c.cache)
			}
		}
	}
}
