package ui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin/staff/reports"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin/unseen"
	_ "github.com/yspoof/templstack/ui/internal/mwtest/administrators" // for its procedure
)

// markStaff stands for the middleware of a group below admin.
func markStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Staff", "1")
		next.ServeHTTP(w, r)
	})
}

// The chain of a group below admin; nothing is registered for unseen,
// reports and administrators.
var staffChain = gen.Chain(adminChain, mwPkg+"/admin/staff", markStaff)

// A package without a chain of its own is behind the chain of the nearest
// registered package above it by import path, whatever the generator saw.
func TestUnseenPackagesBehindTheirDirectory(t *testing.T) {
	wantRedirectAnswer(t, "unseen call signed out", call("mw.unseen.purge", ""), "/signin")
	if rw := call("mw.unseen.purge", "ana"); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), `"ana"`) {
		t.Errorf("unseen call signed in: %d %q", rw.Code, rw.Body)
	}
	wantRedirectAnswer(t, "unseen shard signed out", shardRequest("mw.unseen.stats", ""), "/signin")
	// Below two guards: the innermost, which holds the outer.
	wantRedirectAnswer(t, "below two guards signed out", call("mw.reports.hidden", ""), "/signin")
	if rw := call("mw.reports.hidden", "ana"); rw.Code != http.StatusOK || rw.Header().Get("X-Staff") != "1" {
		t.Errorf("below two guards signed in: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	// Beside admin, with a path that starts with admin's: public.
	before := middlewareRuns.Load()
	if rw := call("mw.administrators.open", ""); rw.Code != http.StatusOK || middlewareRuns.Load() != before {
		t.Errorf("beside admin: %d %q", rw.Code, rw.Body)
	}
}

// The placement rule applies to a shard of a package without a chain of
// its own.
func TestPlacingAnUnseenShard(t *testing.T) {
	stats := ui.Page(func(*http.Request) templ.Component { return unseen.Stats.Component() })
	serve := func(h http.Handler) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("X-User", "ana")
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	if rw := serve(gen.Behind(adminChain, stats)); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "unseen stats of ana") {
		t.Errorf("behind admin: %d %q", rw.Code, rw.Body)
	}
	captureLog(t)
	if rw := serve(stats); rw.Code != http.StatusInternalServerError {
		t.Errorf("without middleware: %d %q", rw.Code, rw.Body)
	}
}

// The two-chains rule holds for an inherited chain.
func TestTwoChainsInherited(t *testing.T) {
	v, _ := inheritedChainsPanic().(string)
	for _, want := range []string{`"mw.reports.twochains"`, mwPkg + "/admin/staff", mwPkg + "/public"} {
		if !strings.Contains(v, want) {
			t.Errorf("panic %q does not name %s", v, want)
		}
	}
}

// inheritedChainsPanic is what creating mw.reports.twochains panicked with:
// once in the test binary, as the creations of middleware_test.go.
var inheritedChainsPanic = sync.OnceValue(func() any { return recovered(reports.TwoChains) })
