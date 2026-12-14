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
	failRefused  = NewProc1("uiFailTest.refused", func(cx *Cx, id int) bool { cx.Fail(http.StatusForbidden); return true })
	failValue    = NewProc0("uiFailTest.value", func(cx *Cx) string { cx.Fail(http.StatusConflict); return "saved" })
	failTwice    = NewProc0("uiFailTest.twice", func(cx *Cx) int { cx.Fail(401); cx.Fail(410); return 0 })
	failNoText   = NewProc0("uiFailTest.noText", func(cx *Cx) int { cx.Fail(499); return 0 })
	failRedirect = NewProc0("uiFailTest.redirect", func(cx *Cx) int { cx.Fail(401); cx.Redirect("/login"); return 0 })
	failAfter    = NewProc0("uiFailTest.after", func(cx *Cx) int { cx.Redirect("/login"); cx.Fail(401); return 0 })
	failPanic    = NewProc0("uiFailTest.panic", func(cx *Cx) int { cx.Fail(403); panic("secret detail") })
	failRange    = NewProc0("uiFailTest.range", func(cx *Cx) int { cx.Fail(302); return 0 })
	// A result that does not encode does not matter once the call failed.
	failBadText = NewProc0("uiFailTest.badText", func(cx *Cx) string { cx.Fail(403); return "\xff" })

	shardFail          = NewShard0("uiFailTest.shard", func() templ.Component { return wrapIn("<p>secret", Fail(401), "</p>") })
	shardFailFunction  = NewShard0("uiFailTest.shardFunction", func() templ.Component { return Fail(503) })
	shardFailSwallowed = NewShard0("uiFailTest.shardSwallowed", func() templ.Component {
		return then(text("<p>secret</p>"), Fail(403), text("<p>secret</p>"))
	})
	shardFailRedirect = NewShard0("uiFailTest.shardRedirect", func() templ.Component { return then(Redirect("/login"), Fail(401)) })
	shardFailRange    = NewShard0("uiFailTest.shardRange", func() templ.Component { return Fail(200) })
)

// wantEndpointFailure checks the plain answer of a call or shard request
// that failed with status.
func wantEndpointFailure(t *testing.T, what string, rw *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	h := rw.Header()
	if rw.Code != status || rw.Body.String() != body+"\n" || h.Get("Cache-Control") != "no-store" {
		t.Errorf("%s: %d %q %v; want %d %q", what, rw.Code, rw.Body, h, status, body)
	}
	if h.Get(redirectHeader) != "" || h.Get(pageHeader) != "" || h.Get("X-Templstack-Token") != "" || h.Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("%s: headers %v", what, h)
	}
}

func TestProcedureFail(t *testing.T) {
	log := captureCallLog(t)
	wantEndpointFailure(t, "refused", postCall("uiFailTest.refused", `["7"]`, nil), 403, "Forbidden")
	wantEndpointFailure(t, "value ignored", postCall("uiFailTest.value", `[]`, nil), 409, "Conflict")
	wantEndpointFailure(t, "last wins", postCall("uiFailTest.twice", `[]`, nil), 410, "Gone")
	wantEndpointFailure(t, "status without a text", postCall("uiFailTest.noText", `[]`, nil), 499, "499")
	wantEndpointFailure(t, "result not encoded", postCall("uiFailTest.badText", `[]`, nil), 403, "Forbidden")
	wantEndpointRedirect(t, "redirect wins", postCall("uiFailTest.redirect", `[]`, nil), "/login")
	wantEndpointRedirect(t, "redirect wins, failure after", postCall("uiFailTest.after", `[]`, nil), "/login")
	if log.Len() != 0 {
		t.Errorf("log %s", log)
	}
}

func TestProcedureFailErrors(t *testing.T) {
	for name, logs := range map[string][]string{
		"uiFailTest.panic": {"procedure failed", "secret detail"},
		"uiFailTest.range": {"procedure failed", "uiFailTest.range", "cx.Fail: status 302 is not from 400 to 599"},
	} {
		log := captureCallLog(t)
		rw := postCall(name, `[]`, nil)
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "secret") {
			t.Errorf("%s: %d %q", name, rw.Code, rw.Body)
		}
		for _, want := range logs {
			if !strings.Contains(log.String(), want) {
				t.Errorf("%s: log does not hold %q: %s", name, want, log)
			}
		}
	}
}

func TestShardFail(t *testing.T) {
	const body = `{"instance":"1","args":[],"signals":{}}`
	withTokens(t, true)
	log := captureShardLog(t)
	wantEndpointFailure(t, "render", postShard("uiFailTest.shard", body, nil), 401, "Unauthorized")
	wantEndpointFailure(t, "function", postShard("uiFailTest.shardFunction", body, nil), 503, "Service Unavailable")
	wantEndpointFailure(t, "swallowed", postShard("uiFailTest.shardSwallowed", body, nil), 403, "Forbidden")
	wantEndpointRedirect(t, "redirect wins", postShard("uiFailTest.shardRedirect", body, nil), "/login")
	if log.Len() != 0 {
		t.Errorf("log %s", log)
	}
	rw := postShard("uiFailTest.shardRange", body, nil)
	if rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "shard failed") || !strings.Contains(log.String(), "ui.Fail: status 200 is not from 400 to 599") {
		t.Errorf("out of range: %d, log %s", rw.Code, log)
	}
}

// A shard placed in a page that fails while the page renders makes the
// page fail with its status.
func TestShardFailInAPage(t *testing.T) {
	h := route(pageFn(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "<p>secret</p>")
		return shardFailSwallowed.Component().Render(ctx, w)
	})), statusPages(showStatus("near")))
	wantFailure(t, "shard in a page", get(h, http.MethodGet), 403, "<h1>near 403</h1>", true)
}
