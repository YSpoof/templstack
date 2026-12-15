package ui

import (
	"net/http"
	"strings"
	"testing"
)

// The procedures and the form of these tests, with names unique in the
// package's tests.
var (
	_ = NewProc0("uiRefreshPageTest.page", func(cx *Cx) int { cx.RefreshPage(); return 1 })
	_ = NewProc0("uiRefreshPageTest.redirect", func(cx *Cx) int { cx.RefreshPage(); cx.Redirect("/done"); return 0 })
	_ = NewProc0("uiRefreshPageTest.fail", func(cx *Cx) int { cx.RefreshPage(); cx.Fail(http.StatusConflict); return 0 })
	_ = NewForm("uiRefreshPageTest.form", func(cx *Cx, in struct{ Case string }) error {
		cx.RefreshPage()
		if in.Case == "stay" {
			cx.Stay()
		}
		return nil
	})
)

// Scenarios "Procedure answer" and "Redirect wins" of "Procedures refresh
// the page": the header on a success only.
func TestCxRefreshPageHeader(t *testing.T) {
	captureCallLog(t)
	for _, tt := range []struct {
		proc   string
		status int
		want   bool
	}{
		{"uiRefreshPageTest.page", 200, true},
		{"uiRefreshPageTest.redirect", 204, false},
		{"uiRefreshPageTest.fail", 409, false},
		{"uiRefreshTest.none", 200, false},
	} {
		rw := postCall(tt.proc, `[]`, nil)
		if rw.Code != tt.status || (rw.Header().Get(refreshPageHeader) == "1") != tt.want || len(rw.Header().Values(refreshPageHeader)) > 1 {
			t.Errorf("%s: %d %v, want %d with the header %v", tt.proc, rw.Code, rw.Header(), tt.status, tt.want)
		}
	}
}

// Scenarios "Form that stays", "Form without a stay" and "Document
// submission": only the runtime's stay answer carries the header.
func TestCxRefreshPageInAForm(t *testing.T) {
	post := func(c string, runtime bool) *http.Response {
		return submit(editPage(false), "/items?_form=uiRefreshPageTest.form", "Case="+c, runtime, nil).Result()
	}
	if r := post("stay", true); r.StatusCode != http.StatusNoContent || r.Header.Get(stayHeader) != "1" || r.Header.Get(refreshPageHeader) != "1" {
		t.Errorf("runtime stay: %d %v", r.StatusCode, r.Header)
	}
	if r := post("go", true); r.StatusCode != http.StatusNoContent || r.Header.Get(redirectHeader) != "/items" || r.Header.Values(refreshPageHeader) != nil {
		t.Errorf("runtime without a stay: %d %v", r.StatusCode, r.Header)
	}
	if r := post("stay", false); r.StatusCode != http.StatusSeeOther || r.Header.Values(refreshPageHeader) != nil {
		t.Errorf("document stay: %d %v", r.StatusCode, r.Header)
	}
}

// ui.RefreshPage runs in the browser only: on the server it panics, as
// ui.Go does.
func TestRefreshPagePanicsOnTheServer(t *testing.T) {
	defer func() {
		if p, _ := recover().(string); !strings.Contains(p, "ui.RefreshPage") || !strings.Contains(p, "browser only") {
			t.Errorf("panic %q", p)
		}
	}()
	RefreshPage()
}
