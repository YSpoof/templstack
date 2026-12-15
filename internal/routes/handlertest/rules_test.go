package handlertest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realguard"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/rootparam"
	"github.com/yspoof/templstack/ui"
)

// behindRules puts h behind rules that would match every path the
// generated handler's tests of unclean paths, of OPTIONS * and of the
// framework's paths send, if they applied to them. ui.Rules keeps its own
// copy of the clean-path and prefix tests; these runs keep the two equal.
func behindRules(h http.Handler) http.Handler {
	return ui.Rules(h,
		ui.Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
		ui.Rule{Path: "/{first}/{rest...}", Redirect: "/", Status: http.StatusPermanentRedirect},
		ui.Rule{Path: "/{first}", Redirect: "/", Status: http.StatusPermanentRedirect},
	)
}

// TestRulesLeaveFrameworkPaths: the framework's paths of
// TestParameterFirstHandler in any spelling, with or without the slash, and
// every path not in its canonical spelling reach the generated handler
// behind rules untouched, without a rule's header.
func TestRulesLeaveFrameworkPaths(t *testing.T) {
	h := behindRules(rootparam.Handler())
	serve(t, h, []exchange{
		{"GET", "/_templstack/runtime.js", 200, "assets /_templstack/runtime.js"},
		{"GET", "/_templstack/members", 200, "assets /_templstack/members"},
		{"GET", "/_templstack", 200, "assets /_templstack"},
		{"GET", "/%5Ftemplstack", 307, ""},
		{"GET", "/%5ftemplstack/runtime.js", 307, ""},
		{"GET", "/%5Ftemplstack%2Fmembers", 307, ""},
		{"GET", "/%61na", 307, ""}, // another spelling: the handler's redirect first
		{"POST", "/_templstack/call/x", 200, "assets /_templstack/call/x"},
	})
	for _, path := range []string{"/_templstack/runtime.js", "/_templstack", "/%5Ftemplstack/runtime.js", "/%5ftemplstack"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if got := rec.Header().Get("X-Robots-Tag"); got != "" {
			t.Errorf("%s: X-Robots-Tag %q, want none", path, got)
		}
	}
	// The rules apply elsewhere: the page /ana is redirected.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/ana", nil))
	if rec.Code != 308 || rec.Header().Get("Location") != "/" || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("/ana: %d %v, want 308 to / with X-Robots-Tag", rec.Code, rec.Header())
	}
}

// TestRulesBeforeGuards: the rules run before the request record and every
// directory's middleware. A redirect rule answers a path under realguard's
// guarded admin without the guard running, so without its 303 and its
// cookie; a header rule's header lands on the guard's own answer.
func TestRulesBeforeGuards(t *testing.T) {
	if rec := request(realguard.Handler(), "GET", "/admin/old"); rec.Code != 303 {
		t.Fatalf("without rules: %d, want the guard's 303", rec.Code)
	}
	h := ui.Rules(realguard.Handler(),
		ui.Rule{Path: "/admin", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
		ui.Rule{Path: "/admin/old", Redirect: "/admin", Status: http.StatusPermanentRedirect},
	)
	rec := request(h, "GET", "/admin/old")
	if rec.Code != 308 || rec.Header().Get("Location") != "/admin" || rec.Header().Values("Set-Cookie") != nil {
		t.Errorf("redirect rule under the guard: %d %v, want 308 to /admin without a cookie", rec.Code, rec.Header())
	}
	rec = request(h, "GET", "/admin")
	if rec.Code != 303 || rec.Header().Get("Location") != "/signin" || rec.Header().Get("X-Robots-Tag") != "noindex" ||
		len(rec.Header().Values("Set-Cookie")) != 1 {
		t.Errorf("header rule on the guard's answer: %d %v, want 303 to /signin with the header and the cookie", rec.Code, rec.Header())
	}
}
