package ui

import (
	"encoding/json/v2"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// The procedures of these tests, with names unique in the package's tests.
var (
	_ = NewProc1("uiEmitTest.toast", func(cx *Cx, d string) int { cx.Emit("app:toast", d); return 1 })
	_ = NewProc0("uiEmitTest.two", func(cx *Cx) int {
		cx.Emit("app:toast", "a")
		cx.Emit("cart-changed")
		return 2
	})
	_ = NewProc0("uiEmitTest.redirect", func(cx *Cx) int {
		cx.Emit("app:toast", "welcome")
		cx.Redirect("/account")
		return 0
	})
	_ = NewProc1("uiEmitTest.named", func(cx *Cx, name string) int { cx.Emit(name); return 0 })
	_ = NewProc1("uiEmitTest.many", func(cx *Cx, n int) int {
		for range n {
			cx.Emit("app:tick")
		}
		return n
	})
	_ = NewProc0("uiEmitTest.details", func(cx *Cx) int { cx.Emit("app:toast", "a", "b"); return 0 })
	_ = NewProc0("uiEmitTest.panic", func(cx *Cx) int { cx.Emit("app:toast"); panic("boom") })
	_ = NewProc0("uiEmitTest.none", func(cx *Cx) int { return 0 })
	_ = NewProc0("uiEmitTest.refusedRedirect", func(cx *Cx) int {
		cx.Emit("app:toast")
		cx.Redirect("//evil.example")
		return 0
	})
)

// Scenarios "Toast from a procedure", "Text outside ASCII" and "Invalid
// UTF-8 in a detail".
func TestEmitHeader(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{`["saved"]`, `[["app:toast","saved"]]`},
		{`["olá ✓"]`, `[["app:toast","ol\u00e1 \u2713"]]`},
		{`["😀"]`, `[["app:toast","\ud83d\ude00"]]`},
		{`["a\"b\\c\u0001\u007f"]`, `[["app:toast","a\"b\\c\u0001\u007f"]]`},
		{`[""]`, `[["app:toast",""]]`},
		// CR, LF and NUL would end or break a header line.
		{`["a\r\nb\u0000c"]`, `[["app:toast","a\u000d\u000ab\u0000c"]]`},
	} {
		rw := postCall("uiEmitTest.toast", c.body, nil)
		if rw.Code != http.StatusOK || rw.Header().Get(emitHeader) != c.want {
			t.Errorf("%s: %d %q, want 200 with %s", c.body, rw.Code, rw.Header().Get(emitHeader), c.want)
		}
		// JSON readers see the text the procedure emitted.
		var pairs [][]string
		if err := json.Unmarshal([]byte(rw.Header().Get(emitHeader)), &pairs); err != nil {
			t.Errorf("%s: %v", c.body, err)
		}
	}
	rw := postCall("uiEmitTest.two", `[]`, nil)
	if got := rw.Header().Get(emitHeader); got != `[["app:toast","a"],["cart-changed",""]]` {
		t.Errorf("two events: %q", got)
	}
	if rw := postCall("uiEmitTest.none", `[]`, nil); rw.Header().Values(emitHeader) != nil {
		t.Errorf("no events: header %q", rw.Header().Values(emitHeader))
	}
}

// A detail that is not valid UTF-8 is sent with U+FFFD, measured after
// the replacement.
func TestEmitHeaderInvalidUTF8(t *testing.T) {
	got, err := render.EmitHeader([]render.AppEvent{{Name: "app:toast", Detail: "a\xffb"}})
	if err != nil || got != `[["app:toast","a\ufffdb"]]` {
		t.Errorf("%q, %v", got, err)
	}
}

// Scenario "Emit and redirect".
func TestEmitWithRedirect(t *testing.T) {
	rw := postCall("uiEmitTest.redirect", `[]`, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/account" ||
		rw.Header().Get(emitHeader) != `[["app:toast","welcome"]]` {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
}

// Scenarios "Standard event name", "Too many events" and "Detail too
// long", a second detail, and a header over its limit: a 500, logged with
// the procedure and the reason, never the detail.
func TestEmitRefused(t *testing.T) {
	long := strings.Repeat("s", render.MaxDetailBytes+1)
	for _, c := range []struct{ name, body, reason string }{
		{"uiEmitTest.named", `["click"]`, `event \"click\" refused`},
		{"uiEmitTest.named", `["toast"]`, `event \"toast\" refused`},
		{"uiEmitTest.named", `["Templstack:navigate"]`, "does not start with templstack:"},
		{"uiEmitTest.named", `["app:` + strings.Repeat("a", 61) + `"]`, "refused"},
		{"uiEmitTest.many", `["9"]`, "more than 8 events"},
		{"uiEmitTest.toast", `["` + long + `"]`, "257 bytes, over the limit of 256"},
		{"uiEmitTest.details", `[]`, "2 details"},
	} {
		log := captureCallLog(t)
		rw := postCall(c.name, c.body, nil)
		if rw.Code != http.StatusInternalServerError || rw.Header().Values(emitHeader) != nil {
			t.Errorf("%s %s: %d %v, want 500 without the header", c.name, c.body, rw.Code, rw.Header())
		}
		if !strings.Contains(log.String(), c.name) || !strings.Contains(log.String(), c.reason) || strings.Contains(log.String(), long) {
			t.Errorf("%s %s: log %s", c.name, c.body, log)
		}
	}
	if rw := postCall("uiEmitTest.many", `["8"]`, nil); rw.Code != http.StatusOK {
		t.Errorf("8 events: %d", rw.Code)
	}
	// Eight details of 256 bytes, each character escaped: over 4096 bytes.
	var events []render.AppEvent
	for range render.MaxAppEvents {
		events = append(events, render.AppEvent{Name: "app:toast", Detail: strings.Repeat("\x01", 256)})
	}
	if _, err := render.EmitHeader(events); err == nil || !strings.Contains(err.Error(), "over the limit of 4096") {
		t.Errorf("long header: %v", err)
	}
}

// A panic emits nothing; a refused redirect answers 500, whose emit header
// the browser ignores.
func TestEmitPanic(t *testing.T) {
	captureCallLog(t)
	if rw := postCall("uiEmitTest.panic", `[]`, nil); rw.Code != http.StatusInternalServerError || rw.Header().Values(emitHeader) != nil {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
	if rw := postCall("uiEmitTest.refusedRedirect", `[]`, nil); rw.Code != http.StatusInternalServerError {
		t.Errorf("refused redirect: %d", rw.Code)
	}
}

// The name rule and the limits are the shared table's.
func TestSharedEventNames(t *testing.T) {
	table := readProcedures(t)
	if len(table.EventNames) < 10 {
		t.Errorf("%d cases", len(table.EventNames))
	}
	for _, c := range table.EventNames {
		if got := render.ValidAppEvent(c.Value); got != c.Valid {
			t.Errorf("%q: server says %v, the table %v", c.Value, got, c.Valid)
		}
	}
	l := table.EventLimits
	if l.NameBytes != render.MaxAppEventName || l.Events != render.MaxAppEvents || l.DetailBytes != render.MaxDetailBytes || l.HeaderBytes != render.MaxEmitHeader {
		t.Errorf("limits of the table %+v differ from the server's", l)
	}
}
