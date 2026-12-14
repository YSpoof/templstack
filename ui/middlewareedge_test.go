package ui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
	_ "github.com/yspoof/templstack/ui/internal/mwtest/dotted.v2" // for its procedure
)

// loseContext hands on a request whose context does not derive from the
// one it got.
func loseContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.Background()))
	})
}

// A middleware that loses the request's context loses its target: 500,
// logged, and the handler does not run.
func TestLostContext(t *testing.T) {
	ran := false
	h := gen.Behind(gen.Chain(nil, "example.com/lost", loseContext), http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ran = true }))
	log := captureLog(t)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
	if rw.Code != http.StatusInternalServerError || ran || !strings.Contains(log.String(), "does not derive") {
		t.Errorf("%d, ran %v, log %q", rw.Code, ran, log)
	}
}

// signOut clears the session cookie and redirects, as a sign-out does.
func signOut(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session", MaxAge: -1})
		w.Header().Add("Vary", "Cookie")
		http.Redirect(w, r, "/signin", http.StatusSeeOther)
	})
}

// The translated redirect keeps the headers the middleware set, for a page
// fetch by GET and by HEAD.
func TestTranslatedRedirectKeepsHeaders(t *testing.T) {
	h := gen.Behind(gen.Chain(nil, "example.com/signout", signOut), handled)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		r := httptest.NewRequest(method, "/", nil)
		r.Header.Set("X-Templstack-Navigate", "1")
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		wantRedirectAnswer(t, method, rw, "/signin")
		if got := rw.Header().Values("Vary"); !slices.Equal(got, []string{"Cookie", "X-Templstack-Navigate"}) {
			t.Errorf("%s: Vary %q", method, got)
		}
		if got := rw.Header().Get("Set-Cookie"); !strings.HasPrefix(got, "session=;") {
			t.Errorf("%s: Set-Cookie %q", method, got)
		}
		if rw.Header().Get("X-Templstack-Page") == "" {
			t.Errorf("%s: no page header", method)
		}
	}
}

// A procedure of a package whose import path has a dot in its last
// element, which the runtime writes %2e in its frames, is behind the chain
// registered for that path.
func TestDottedPackagePath(t *testing.T) {
	gen.Chain(nil, mwPkg+"/dotted.v2", requireUser)
	wantRedirectAnswer(t, "signed out", call("mw.dotted.proc", ""), "/signin")
	if rw := call("mw.dotted.proc", "ana"); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "dotted") {
		t.Errorf("signed in: %d %q", rw.Code, rw.Body)
	}
}
