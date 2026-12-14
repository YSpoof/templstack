package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// The procedures and shards of these tests, with names unique in the
// package's tests.
var (
	redirectSignIn = NewProc1("uiRedirectTest.signIn", func(cx *Cx, password string) bool {
		if password == "right" {
			cx.Redirect("/account")
		}
		return false
	})
	redirectValue   = NewProc0("uiRedirectTest.value", func(cx *Cx) int { cx.Redirect("/a"); return 7 })
	redirectTwice   = NewProc0("uiRedirectTest.twice", func(cx *Cx) int { cx.Redirect("/a"); cx.Redirect("/b"); return 0 })
	redirectRefused = NewProc0("uiRedirectTest.refused", func(cx *Cx) int { cx.Redirect("//evil.example"); return 0 })
	redirectPanic   = NewProc0("uiRedirectTest.panic", func(cx *Cx) int { cx.Redirect("/a"); panic("secret detail") })
	// A result that does not encode does not matter once the call redirected.
	redirectBadText = NewProc0("uiRedirectTest.badText", func(cx *Cx) string { cx.Redirect("/a"); return "\xff" })

	redirectEmpty        = NewProc0("uiRedirectTest.empty", func(cx *Cx) int { cx.Redirect(""); return 7 })
	redirectThenEmpty    = NewProc0("uiRedirectTest.thenEmpty", func(cx *Cx) int { cx.Redirect("/x"); cx.Redirect(""); return 7 })
	redirectEmptyFailure = NewProc0("uiRedirectTest.emptyFailure", func(cx *Cx) int { cx.Redirect(""); cx.Fail(http.StatusForbidden); return 7 })
	redirectExternal     = NewProc0("uiRedirectTest.external", func(cx *Cx) int { cx.Redirect("https://pay.example/checkout?id=1"); return 0 })

	shardRedirect        = NewShard0("uiRedirectTest.shard", func() templ.Component { return wrapIn("<p>", Redirect("/login"), "</p>") })
	shardMoved           = NewShard0("uiRedirectTest.shardMoved", func() templ.Component { return Moved("/login") })
	shardRedirectRefused = NewShard0("uiRedirectTest.shardRefused", func() templ.Component { return Redirect("//evil.example") })
	shardSwallowed       = NewShard0("uiRedirectTest.shardSwallowed", func() templ.Component {
		return then(text("<p>a</p>"), Redirect("/login"), text("<p>b</p>"))
	})
	shardExternal       = NewShard0("uiRedirectTest.shardExternal", func() templ.Component { return Redirect("https://pay.example/checkout?id=1") })
	shardEmpty          = NewShard0("uiRedirectTest.shardEmpty", func() templ.Component { return Redirect("") })
	shardEmptySwallowed = NewShard0("uiRedirectTest.shardEmptySwallowed", func() templ.Component {
		return then(text("<p>a</p>"), Redirect(""), text("<p>b</p>"))
	})
)

// An empty destination is a redirect asked for, refused as any other: never
// the procedure's result or the shard's content, never cancelling an earlier
// destination, never beaten by a later Fail.
func TestEndpointRedirectEmpty(t *testing.T) {
	const body = `{"instance":"1","args":[],"signals":{}}`
	withTokens(t, true)
	for _, test := range []struct {
		name  string
		shard bool
	}{
		{"uiRedirectTest.empty", false},
		{"uiRedirectTest.thenEmpty", false},
		{"uiRedirectTest.emptyFailure", false},
		{"uiRedirectTest.shardEmpty", true},
		{"uiRedirectTest.shardEmptySwallowed", true},
	} {
		log := captureCallLog(t)
		var rw *httptest.ResponseRecorder
		if test.shard {
			rw = postShard(test.name, body, nil)
		} else {
			rw = postCall(test.name, `[]`, nil)
		}
		if rw.Code != http.StatusInternalServerError || rw.Header().Get(redirectHeader) != "" || strings.Contains(rw.Body.String(), "<p>") {
			t.Errorf("%s: %d %q %v", test.name, rw.Code, rw.Body, rw.Header())
		}
		if !strings.Contains(log.String(), "redirect destination refused") || !strings.Contains(log.String(), `destination=""`) || !strings.Contains(log.String(), test.name) {
			t.Errorf("%s: log %s", test.name, log)
		}
	}
}

// A procedure and a shard may redirect to an absolute URL of an admitted
// origin.
func TestEndpointRedirectAdmitted(t *testing.T) {
	admit(t, "https://pay.example")
	withTokens(t, true)
	wantEndpointRedirect(t, "procedure", postCall("uiRedirectTest.external", `[]`, nil), "https://pay.example/checkout?id=1")
	wantEndpointRedirect(t, "shard", postShard("uiRedirectTest.shardExternal", `{"instance":"1","args":[],"signals":{}}`, nil), "https://pay.example/checkout?id=1")
}

// wantEndpointRedirect checks the 204 answer of a call or shard request.
func wantEndpointRedirect(t *testing.T, what string, rw *httptest.ResponseRecorder, to string) {
	t.Helper()
	h := rw.Header()
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || h.Get(redirectHeader) != to || h.Get("Cache-Control") != "no-store" {
		t.Errorf("%s: %d %q %v; want 204 to %q", what, rw.Code, rw.Body, h, to)
	}
	if h.Get("Location") != "" || h.Get(pageHeader) != "" || h.Get("X-Templstack-Token") != "" || h.Get("Content-Type") != "" {
		t.Errorf("%s: headers %v", what, h)
	}
}

func TestProcedureRedirect(t *testing.T) {
	wantEndpointRedirect(t, "sign-in", postCall("uiRedirectTest.signIn", `["right"]`, nil), "/account")
	if rw := postCall("uiRedirectTest.signIn", `["wrong"]`, nil); rw.Code != 200 || rw.Header().Get(redirectHeader) != "" {
		t.Errorf("no redirect: %d %v", rw.Code, rw.Header())
	}
	wantEndpointRedirect(t, "value ignored", postCall("uiRedirectTest.value", `[]`, nil), "/a")
	wantEndpointRedirect(t, "last wins", postCall("uiRedirectTest.twice", `[]`, nil), "/b")
	wantEndpointRedirect(t, "result not encoded", postCall("uiRedirectTest.badText", `[]`, nil), "/a")
}

func TestProcedureRedirectFails(t *testing.T) {
	for name, logs := range map[string][]string{
		"uiRedirectTest.refused": {"redirect destination refused", "//evil.example", "uiRedirectTest.refused"},
		"uiRedirectTest.panic":   {"procedure failed", "secret detail"},
	} {
		log := captureCallLog(t)
		rw := postCall(name, `[]`, nil)
		if rw.Code != http.StatusInternalServerError || rw.Header().Get(redirectHeader) != "" || strings.Contains(rw.Body.String(), "evil") || strings.Contains(rw.Body.String(), "secret") {
			t.Errorf("%s: %d %q %v", name, rw.Code, rw.Body, rw.Header())
		}
		for _, want := range logs {
			if !strings.Contains(log.String(), want) {
				t.Errorf("%s: log does not hold %q: %s", name, want, log)
			}
		}
	}
}

func TestShardRedirect(t *testing.T) {
	const body = `{"instance":"1","args":[],"signals":{}}`
	withTokens(t, true)
	for _, name := range []string{"uiRedirectTest.shard", "uiRedirectTest.shardMoved", "uiRedirectTest.shardSwallowed"} {
		wantEndpointRedirect(t, name, postShard(name, body, nil), "/login")
	}
	log := captureShardLog(t)
	rw := postShard("uiRedirectTest.shardRefused", body, nil)
	if rw.Code != http.StatusInternalServerError || rw.Header().Get(redirectHeader) != "" || strings.Contains(rw.Body.String(), "evil") {
		t.Errorf("refused: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	if !strings.Contains(log.String(), "redirect destination refused") || !strings.Contains(log.String(), "uiRedirectTest.shardRefused") {
		t.Errorf("log %s", log)
	}
}

// A shard placed in a page that redirects while the page renders makes the
// page redirect.
func TestShardRedirectInAPage(t *testing.T) {
	h := Page(func(r *http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return shardRedirect.Component().Render(ctx, w)
		})
	})
	wantRedirect(t, "shard in a page", serve(h, http.MethodGet, false), 303, "/login")
}
