package ui

import (
	"net/http"
	"sync/atomic"
	"testing"
)

// The procedure and form that refresh resources in these tests;
// resourceFormRuns counts the runs of the form's function.
var (
	resourceFormRuns atomic.Int64

	_ = NewProc1("uiResourceTest.refresh", func(cx *Cx, how string) int {
		switch how {
		case "both":
			cx.Refresh(resourceShard, resourceRows)
		case "redirect":
			cx.Refresh(resourceRows)
			cx.Redirect("/done")
		case "fail":
			cx.Refresh(resourceRows)
			cx.Fail(http.StatusConflict)
		case "panic":
			cx.Refresh(resourceRows)
			panic("after the refresh")
		default:
			cx.Refresh(resourceRows, resourceHow, resourceRows)
			cx.Refresh(&resourceHow)
		}
		return 1
	})
	_ = NewForm("uiResourceTest.form", func(cx *Cx, in struct{ Case string }) error {
		resourceFormRuns.Add(1)
		cx.Refresh(resourceRows)
		if in.Case == "stay" {
			cx.Stay()
		}
		return nil
	})
)

// Scenarios "A shard and a resource", "Redirect" and "A resource named":
// resources in their own header, each once in order of first naming,
// shards in theirs; none on a failure or a redirect.
func TestResourceRefresh(t *testing.T) {
	for _, c := range []struct {
		how, shards, resources string
	}{
		{"names", "", "uiResourceTest.rows,uiResourceTest.how"},
		{"both", "uiResourceTest.shard", "uiResourceTest.rows"},
		{"redirect", "", ""},
		{"fail", "", ""},
		{"panic", "", ""},
	} {
		rw := postCall("uiResourceTest.refresh", `["`+c.how+`"]`, nil)
		if got := rw.Header().Get(resourcesHeader); got != c.resources {
			t.Errorf("%s: %s %q, want %q", c.how, resourcesHeader, got, c.resources)
		}
		if got := rw.Header().Get(refreshHeader); got != c.shards {
			t.Errorf("%s: %s %q, want %q", c.how, refreshHeader, got, c.shards)
		}
	}
	mustPanic(t, "a resource never created", func() { (&Cx{}).Refresh(Resource1[int, int]{}) }, "resource that was never created")
	// A form's stay answer carries it; its redirect does not.
	page := pageOf(text("<p>items</p>"))
	if rw := submit(page, "/items?_form=uiResourceTest.form", "Case=stay", true, nil); rw.Code != http.StatusNoContent || rw.Header().Get(resourcesHeader) != "uiResourceTest.rows" {
		t.Errorf("stay: %d %v", rw.Code, rw.Header())
	}
	if rw := submit(page, "/items?_form=uiResourceTest.form", "Case=go", true, nil); rw.Header().Get(resourcesHeader) != "" {
		t.Errorf("redirect: %d %v", rw.Code, rw.Header())
	}
}
