package ui

import (
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// The shards and procedures of these tests, with names unique in the
// package's tests.
var (
	refreshList    = NewShard0("uiRefreshTest.list", func() templ.Component { return text("<ul></ul>") })
	refreshSummary = NewShard1("uiRefreshTest.summary", func(n int) templ.Component { return text("<p></p>") })

	refreshTwo      = NewProc0("uiRefreshTest.two", func(cx *Cx) int { cx.Refresh(refreshList); cx.Refresh(refreshSummary, refreshList); return 1 })
	refreshNone     = NewProc0("uiRefreshTest.none", func(cx *Cx) int { return 1 })
	refreshPanic    = NewProc0("uiRefreshTest.panic", func(cx *Cx) int { cx.Refresh(refreshList); panic("after naming") })
	refreshRedirect = NewProc0("uiRefreshTest.redirect", func(cx *Cx) int { cx.Refresh(refreshList); cx.Redirect("/done"); return 0 })
	refreshFail     = NewProc0("uiRefreshTest.fail", func(cx *Cx) int { cx.Refresh(refreshList); cx.Fail(http.StatusConflict); return 0 })
	refreshZero     = NewProc0("uiRefreshTest.zero", func(cx *Cx) int { cx.Refresh(Shard0{}); return 0 })
)

func TestCxRefreshHeader(t *testing.T) {
	captureCallLog(t)
	tests := []struct {
		proc   string
		status int
		want   string
	}{
		{"uiRefreshTest.two", 200, "uiRefreshTest.list,uiRefreshTest.summary"},
		{"uiRefreshTest.none", 200, ""},
		{"uiRefreshTest.panic", 500, ""},
		{"uiRefreshTest.redirect", 204, ""},
		{"uiRefreshTest.fail", 409, ""},
		{"uiRefreshTest.zero", 500, ""},
	}
	for _, tt := range tests {
		rw := postCall(tt.proc, `[]`, nil)
		if rw.Code != tt.status {
			t.Errorf("%s: status %d, want %d", tt.proc, rw.Code, tt.status)
		}
		got, ok := rw.Header()[refreshHeader]
		if (tt.want == "") == ok || (ok && strings.Join(got, "|") != tt.want) {
			t.Errorf("%s: %s %q, want %q", tt.proc, refreshHeader, got, tt.want)
		}
	}
}

func TestRefreshPanicsOnTheServer(t *testing.T) {
	for _, refresh := range []func(){refreshList.Refresh, refreshSummary.Refresh, Shard2[int, int]{}.Refresh, Shard3[int, int, int]{}.Refresh} {
		func() {
			defer func() {
				if p, _ := recover().(string); !strings.Contains(p, "cx.Refresh") {
					t.Errorf("panic %q does not name cx.Refresh", p)
				}
			}()
			refresh()
		}()
	}
}

// Every shard type is a Shard, so cx.Refresh takes each.
var _ = []Shard{Shard0{}, Shard1[int]{}, Shard2[int, int]{}, Shard3[int, int, int]{}}
