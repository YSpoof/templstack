package uitest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/gated"
	"github.com/yspoof/templstack/ui/uitest/internal/gated/framed"
)

// A page inside a layout renders in the page region: its shards are the
// region's instances, "0.N" and nested "0.N.M", its signals "0:N", and the
// layout's shard keeps the page's numbering. The test tools find, render
// again and clean them as the browser does, behind the root's middleware
// (member m) too.
func TestShardInPageRegion(t *testing.T) {
	c := New(t, gated.Handler())
	page := c.Get("/framed/search?q=river")
	if page.Status != http.StatusOK || !strings.Contains(page.Body, "<!--ts& ") || !strings.Contains(page.Body, `"m":[`) || !strings.Contains(page.Body, `["0:`) {
		t.Fatalf("page: %d, no region, code module or region identity: %s", page.Status, page.Body)
	}
	if clean := page.Clean(); strings.Contains(clean, "ts&") || !strings.Contains(clean, `<main><p class="query">river</p>`) {
		t.Errorf("clean page: %s", clean)
	}
	cases := []struct {
		shard          any
		instance, want string
	}{
		{framed.Menu, "1", `<p class="menu">menu ann</p>`},
		{framed.Results, "0.1", `<p class="results">results river</p>`},
		{framed.Inner, "0.2.1", `<p class="inner">inner river</p>`},
	}
	for _, k := range cases {
		p := page.Shard(k.shard, 1)
		if p.instance != k.instance {
			t.Errorf("%T: instance %q, want %q", k.shard, p.instance, k.instance)
		}
		if a := c.Refresh(p); a.Status != http.StatusOK || a.Clean() != k.want {
			t.Errorf("%T: %d %q, want %q", k.shard, a.Status, a.Clean(), k.want)
		}
	}
	if a := c.Refresh(page.Shard(framed.Results, 1), "sea"); a.Clean() != `<p class="results">results sea</p>` {
		t.Errorf("new value: %d %q", a.Status, a.Clean())
	}
	outer := c.Refresh(page.Shard(framed.Outer, 1))
	inner := outer.Shard(framed.Inner, 1)
	if a := c.Refresh(inner); inner.instance != "0.2.1" || a.Status != http.StatusOK || a.Clean() != `<p class="inner">inner river</p>` {
		t.Errorf("inner in the outer's answer: %q %d %q", inner.instance, a.Status, a.Clean())
	}
}
