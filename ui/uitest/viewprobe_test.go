package uitest

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
)

// recovering wraps h as an application's panic middleware does: it
// recovers, logs and answers 500, counting each recovery in *entered.
func recovering(h http.Handler, entered *int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				*entered++
				slog.Error("handler panic", "value", v)
				http.Error(w, "500", http.StatusInternalServerError)
			}
		}()
		h.ServeHTTP(w, r)
	})
}

// HasView and RendersInBrowser find the tree of a client's handler without
// a panic: an application's recovering middleware around the handler is
// never entered, and the answers are those of the bare handler for a page
// with a view, a marked page, a guarded one, a slash tree's pages, a pattern
// the tree lacks and a malformed one.
func TestViewProbeEntersNoRecover(t *testing.T) {
	withPageData(t)
	fixture.Mark(t, "/data/shares/{token}", gen.SSROff)
	fixture.Mark(t, "/data/guarded/login", gen.CSROff)
	entered := 0
	for _, tc := range []struct {
		name     string
		h        http.Handler
		patterns []string
	}{
		{"fixture", fixture.App(), []string{"/", "/data", "/data/guarded", "/data/guarded/login", "/data/shares/{token}", "/signin", "/members"}},
		{"slashed", slashed.Handler(), slashPatterns},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bare, wrapped := New(t, tc.h), New(t, recovering(tc.h, &entered))
			for _, pattern := range tc.patterns {
				if got, want := wrapped.HasView(pattern), bare.HasView(pattern); got != want {
					t.Errorf("HasView(%q) = %t behind the middleware, %t bare", pattern, got, want)
				}
				if got, want := wrapped.RendersInBrowser(pattern), bare.RendersInBrowser(pattern); got != want {
					t.Errorf("RendersInBrowser(%q) = %t behind the middleware, %t bare", pattern, got, want)
				}
			}
			mustFail(t, func(ft testing.TB) { wrapped.With(ft).HasView("/nowhere") }, "uitest.HasView", `no route tree has a page "/nowhere"`)
			mustFail(t, func(ft testing.TB) { wrapped.With(ft).RendersInBrowser("/a b") }, "uitest.RendersInBrowser", "no route tree has a page")
		})
	}
	if !New(t, recovering(fixture.App(), &entered)).HasView("/data") || New(t, recovering(fixture.App(), &entered)).HasView("/") {
		t.Error("HasView behind the middleware: /data without a view or / with one")
	}
	if entered != 0 {
		t.Errorf("the recovering middleware recovered %d probes", entered)
	}
}

// A probe is answered by the framework before any directory middleware or
// page runs: the guarded page, which answers 403 without the cookie, gets
// the mux's 400 of the request it ends as.
func TestViewProbeRunsNoMiddleware(t *testing.T) {
	probe := &link.Probe{}
	r := httptest.NewRequest(http.MethodGet, "/data/guarded", nil).WithContext(context.WithValue(context.Background(), link.ProbeKey{}, probe))
	w := httptest.NewRecorder()
	fixture.App().ServeHTTP(w, r)
	if probe.Tree == nil || w.Code != http.StatusBadRequest {
		t.Errorf("tree %v, status %d: %q", probe.Tree, w.Code, w.Body)
	}
	plain := httptest.NewRecorder()
	fixture.App().ServeHTTP(plain, httptest.NewRequest(http.MethodGet, "/data/guarded", nil))
	if plain.Code != http.StatusForbidden {
		t.Errorf("the guarded page without the probe: %d", plain.Code)
	}
}
