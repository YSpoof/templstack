package uitest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/gated"
)

// A page of a tree with middleware at its root names the root's code
// module in its signal table (member m): its shards' placed signals still
// resolve in the table, after the first placement of a signal too, in a
// state signal, in a nested shard and in a shard's answer.
func TestShardBehindMiddleware(t *testing.T) {
	c := New(t, gated.Handler())
	page := c.Get("/?q=river")
	if page.Status != http.StatusOK || !strings.Contains(page.Body, `"m":[`) {
		t.Fatalf("page: %d, table without a code module: %s", page.Status, page.Body)
	}
	cases := []struct {
		shard any
		n     int
		want  string
	}{
		{gated.Recent, 1, `<p class="recent">recent river</p>`},
		{gated.Results, 1, `<p class="results">results river</p>`},
		{gated.Tally, 1, `<p class="tally">3</p>`},
		{gated.Tally, 2, `<p class="tally">3</p>`},
		{gated.Inner, 1, `<p class="inner">inner river</p>`},
	}
	for _, k := range cases {
		if a := c.Refresh(page.Shard(k.shard, k.n)); a.Status != http.StatusOK || a.Clean() != k.want {
			t.Errorf("%T %d: %d %q, want %q", k.shard, k.n, a.Status, a.Clean(), k.want)
		}
	}
	if a := c.Refresh(page.Shard(gated.Results, 1), "nothing"); a.Clean() != `<p class="results">results nothing</p>` {
		t.Errorf("new value: %d %q", a.Status, a.Clean())
	}
	outer := c.Refresh(page.Shard(gated.Outer, 1))
	if a := c.Refresh(outer.Shard(gated.Inner, 1)); a.Status != http.StatusOK || a.Clean() != `<p class="inner">inner river</p>` {
		t.Errorf("inner in the outer's answer: %d %q", a.Status, a.Clean())
	}
}
