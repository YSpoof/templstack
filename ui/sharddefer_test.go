package ui

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// The shards of the tests of Defer.
var (
	deferRuns   int
	deferReport = NewShard0("uiDeferTest.report", func() templ.Component { deferRuns++; return text("<p>report</p>") })
	deferPlain  = NewShard0("uiDeferTest.plain", func() templ.Component { return text("<p>plain</p>") })
	deferDetail = NewShard1("uiDeferTest.detail", func(id int) templ.Component { return text("<p>detail</p>") })
	// deferParent places detail deferred, as a shard's content does.
	deferParent = NewShard1("uiDeferTest.parent", func(id int) templ.Component {
		return deferDetail.Defer(id, text("<p>spinner</p>"))
	})
)

// Scenarios "Slow component not run", "No fallback" and "Same instance as
// Component".
func TestShardDeferInAPage(t *testing.T) {
	withTokens(t, false)
	deferRuns = 0
	ctx := NewContext(context.Background())
	html := renderIn(t, ctx, templ.Join(
		deferPlain.Component(),
		deferReport.Defer(text("<p>spinner</p>")),
		deferReport.Defer(nil),
		deferDetail.Defer(7, text("<i>wait</i>")),
	))
	want := `<!--ts# uiDeferTest.plain 1 []--><p>plain</p><!--/ts#-->` +
		`<!--ts# uiDeferTest.report 2 defer []--><p>spinner</p><!--/ts#-->` +
		`<!--ts# uiDeferTest.report 3 defer []--><!--/ts#-->` +
		`<!--ts# uiDeferTest.detail 4 defer ["7"]--><i>wait</i><!--/ts#-->`
	if html != want {
		t.Errorf("rendered\n%s\nwant\n%s", html, want)
	}
	if deferRuns != 0 {
		t.Errorf("the deferred shard's function ran %d times", deferRuns)
	}
}

// Scenario "State in the fallback": the fallback renders in the scope
// around the shard.
func TestShardDeferFallbackScope(t *testing.T) {
	var id string
	fallback := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		id = identityOf(rx.State(ctx, 0))
		return nil
	})
	ctx := NewContext(context.Background())
	renderIn(t, ctx, deferReport.Defer(fallback))
	if id != "0" {
		t.Errorf("the fallback's signal has the identity %q, want 0, of the page", id)
	}
	// Inside a shard placed in the page, the fallback's scope is that shard's.
	outer := NewShard0(uniqueShardName("deferOuter"), func() templ.Component { return deferReport.Defer(fallback) })
	renderIn(t, ctx, outer.Component())
	if id != "2:0" {
		t.Errorf("the fallback's signal has the identity %q, want 2:0, of the enclosing shard", id)
	}
}

// Scenario "Nested deferred shard": in a render again, Defer is Component.
func TestShardDeferInARenderAgain(t *testing.T) {
	withTokens(t, false)
	rw := postShard("uiDeferTest.parent", `{"instance":"3","args":["5"],"signals":{}}`, nil)
	want := `<!--ts# uiDeferTest.detail 3.1 ["5"]--><p>detail</p><!--/ts#-->`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("status %d, body %q; want 200, %q", rw.Code, rw.Body, want)
	}
	// A deferred shard's own load renders its content.
	rw = postShard("uiDeferTest.report", `{"instance":"2","args":[],"signals":{}}`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != "<p>report</p>" {
		t.Errorf("load: status %d, body %q", rw.Code, rw.Body)
	}
}

// The deferred marker carries the render's token like any other.
func TestShardDeferWithTokens(t *testing.T) {
	withTokens(t, true)
	ctx := NewContext(context.Background())
	token := render.From(ctx).Token()
	html := renderIn(t, ctx, deferReport.Defer(nil))
	if want := `<!--ts# ` + token + ` uiDeferTest.report 1 defer []--><!--/ts# ` + token + `-->`; html != want {
		t.Errorf("rendered %s, want %s", html, want)
	}
	if strings.Count(html, "defer") != 1 {
		t.Errorf("%s", html)
	}
}

// The shards of the scope test: a parent whose content places a deferred
// child with a fallback that creates a signal and places a shard, then a
// signal and a sibling shard of its own.
var (
	deferSeen      []string // identity and value of the parent's own signal, per render
	deferScopeKid  = NewShard0("uiDeferTest.kid", func() templ.Component { return text("kid") })
	deferScopeSib  = NewShard0("uiDeferTest.sibling", func() templ.Component { return text("sibling") })
	deferScopeHost = NewShard0("uiDeferTest.host", func() templ.Component {
		fallback := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			rx.State(ctx, "fallback")
			return deferPlain.Component().Render(ctx, w)
		})
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := deferScopeKid.Defer(fallback).Render(ctx, w); err != nil {
				return err
			}
			y := rx.State(ctx, "y0")
			deferSeen = append(deferSeen, identityOf(y)+"="+y.Get())
			return deferScopeSib.Component().Render(ctx, w)
		})
	})
)

// Identities and instance numbers after a deferred shard are the same in a
// page render, where its fallback renders, and in a render again, where the
// shard renders in place: the visitor's value of a later signal is kept.
func TestShardDeferKeepsLaterIdentities(t *testing.T) {
	withTokens(t, false)
	deferSeen = nil
	ctx := NewContext(context.Background())
	page := renderIn(t, ctx, deferScopeHost.Component())
	if !strings.Contains(page, "uiDeferTest.sibling 1.3 ") {
		t.Errorf("page: the sibling is not instance 1.3:\n%s", page)
	}
	rw := postShard("uiDeferTest.host", `{"instance":"1","args":[],"signals":{"1:0":["t","fallback"],"1:1":["t","visitor"]}}`, nil)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "uiDeferTest.sibling 1.3 ") {
		t.Errorf("render again: status %d, the sibling is not instance 1.3:\n%s", rw.Code, rw.Body)
	}
	if want := []string{"1:1=y0", "1:1=visitor"}; !slices.Equal(deferSeen, want) {
		t.Errorf("the later signal: %v, want %v", deferSeen, want)
	}
}
