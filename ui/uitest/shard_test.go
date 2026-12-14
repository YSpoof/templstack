package uitest

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Requirement "Finding a shard on a page": the nth placement in document
// order, nested ones included, in a page and in a shard's answer; a missing
// one fails naming the shard, n and the count found.
func TestShard(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, fixture.App())
		page := c.Get("/")
		if p := page.Shard(fixture.Results, 2); p.instance != "2" || p.args != `[[1,"t","go"],"2"]` {
			t.Errorf("second placement: %+v", p)
		}
		if p := page.Shard(fixture.Inner, 1); p.instance != "3.1" {
			t.Errorf("inner: %+v", p)
		}
		outer := c.Refresh(page.Shard(fixture.Outer, 1))
		if p := outer.Shard(fixture.Inner, 1); outer.Status != http.StatusOK || p.instance != "3.1" {
			t.Errorf("inner in the outer's answer: %d %+v", outer.Status, p)
		}
		mustFail(t, func(ft testing.TB) { c.With(ft).Get("/").Shard(fixture.Results, 3) }, "uitest.Shard", "fixture.results", "placement 3", "holds 2")
		mustFail(t, func(ft testing.TB) { c.With(ft).Get("/").Shard(fixture.Results, 0) }, "placement 0")
		mustFail(t, func(ft testing.TB) { c.With(ft).Get("/").Shard(fixture.Greet, 1) }, "is no declared shard")
	})
}

// Requirement "Rendering a shard again": the placed arguments, new values
// with the signal's identity, and the own state from its initial value.
func TestRefresh(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	page := c.Get("/")
	if a := c.Refresh(page.Shard(fixture.Results, 2)); a.Status != http.StatusOK || a.Clean() != `<ul class="results"><li>go</li><li>gopher</li></ul>` {
		t.Errorf("placed arguments: %d %q", a.Status, a.Clean())
	}
	if a := c.Refresh(page.Shard(fixture.Results, 1), "gol", 5); a.Status != http.StatusOK || a.Clean() != `<ul class="results"><li>golang</li></ul>` {
		t.Errorf("new values: %d %q", a.Status, a.Clean())
	}
	if a := c.Refresh(page.Shard(fixture.Card, 1)); !strings.Contains(a.Clean(), `<p class="card">0</p>`) {
		t.Errorf("own state: %q", a.Clean())
	}
	sent := s.count()
	mustFail(t, func(ft testing.TB) { c.With(ft).Refresh(page.Shard(fixture.Results, 1), "gol") }, "uitest.Refresh", "takes 2 arguments")
	mustFail(t, func(ft testing.TB) { c.With(ft).Refresh(page.Shard(fixture.Results, 1), 1, 5) }, "argument 1")
	mustFail(t, func(ft testing.TB) { c.With(ft).Refresh(Placement{}) }, "uitest.Refresh", "empty")
	if s.count() != sent {
		t.Errorf("%d requests sent for refused refreshes", s.count()-sent)
	}
}

// A page without ui.Scripts announces no token: its shards are not found,
// as the browser binds none of them, and the failure says what to add.
func TestShardWithoutToken(t *testing.T) {
	rc := &render.Context{}
	ctx := render.With(context.Background(), rc)
	start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `[[1,"t","go"],"10"]`)
	page := "<html><body>" + start + "<ul></ul>" + end + "</body></html>"
	mustFail(t, func(ft testing.TB) {
		(&Answer{Status: 200, Header: http.Header{}, Body: page, t: ft}).Shard(fixture.Results, 1)
	},
		"holds 0", "announces no token", "@ui.Scripts()")
	announced := render.RuntimeScriptPrefix + `000000000000000000000000/runtime.js"` + render.TokenAttribute(ctx) + "></script>" + page
	if p := (&Answer{Status: 200, Header: http.Header{}, Body: announced, t: t}).Shard(fixture.Results, 1); p.instance != "1" {
		t.Errorf("with the announcement: %+v", p)
	}
	got := failing(t, func(ft testing.TB) {
		(&Answer{Status: 200, Header: http.Header{}, Body: announced, t: ft}).Shard(fixture.Results, 2)
	})
	if strings.Contains(got, "announces no token") {
		t.Errorf("a page with its token: %q", got)
	}
}
