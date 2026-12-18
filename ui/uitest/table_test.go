package uitest

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenarios "Refresh with the placed value" and "Clean bodies" with a
// signal table: the page's start comment holds [id], the placement the
// table's entry, and Clean drops the table that Body keeps.
func TestPlacementFromTable(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, fixture.App())
		page := c.Get("/")
		if !strings.Contains(page.Body, ` fixture.results 0.2 [["0:1"],"2"]-->`) || !strings.Contains(page.Body, `<!--ts= `) {
			t.Fatalf("the page does not refer to its signal table:\n%s", page.Body)
		}
		if p := page.Shard(fixture.Results, 2); p.args != `[["0:1","t","go"],"2"]` {
			t.Errorf("placement %+v", p)
		}
		if a := c.Refresh(page.Shard(fixture.Results, 2)); a.Status != http.StatusOK || a.Clean() != `<ul class="results"><li>go</li><li>gopher</li></ul>` {
			t.Errorf("refreshed: %d %q", a.Status, a.Clean())
		}
		// A shard answer with a table of its own: Body holds it, Clean not.
		if a := c.Refresh(page.Shard(fixture.Card, 1)); !strings.Contains(a.Body, `<!--ts= `) || strings.Contains(a.Clean(), "ts=") {
			t.Errorf("card answer: Body %q, Clean %q", a.Body, a.Clean())
		}
		if strings.Contains(page.Clean(), "<!--ts=") {
			t.Errorf("Clean kept the signal table:\n%s", page.Clean())
		}
	})
}

// Scenario "Placement without a table entry": Refresh fails naming the
// shard and the identity.
func TestPlacementWithoutTableEntry(t *testing.T) {
	rc := &render.Context{}
	ctx := render.With(context.Background(), rc)
	start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `[[9],"10"]`)
	table := `<!--ts= ` + rc.Token() + ` {"s":[[1,"t","go"]]}-->`
	page := render.PlainRuntimeScriptStart + render.TokenAttribute(ctx) + "></script><body>" + start + "<ul></ul>" + end + table + "</body>"
	p := (&Answer{Status: 200, Header: http.Header{}, Body: page, t: t}).Shard(fixture.Results, 1)
	if p.args != `[[9],"10"]` {
		t.Errorf("placement %+v", p)
	}
	c := New(t, fixture.App())
	mustFail(t, func(ft testing.TB) { c.With(ft).Refresh(p) }, "uitest.Refresh", "shard fixture.results", "9", "signal table")
}

// Clean drops the table of every page that has one and changes nothing in
// one without: no page of the fixture keeps a table or loses other markup.
func TestCleanPagesWithAndWithoutTable(t *testing.T) {
	c := New(t, fixture.App())
	without := 0
	for _, path := range []string{"/", "/signin", "/signup", "/theme", "/welcome"} {
		a := c.Get(path)
		tables := strings.Count(a.Body, "<!--ts= ")
		if tables > 1 || strings.Contains(a.Clean(), "<!--ts=") {
			t.Errorf("%s: %d tables, Clean %q", path, tables, a.Clean())
		}
		if tables == 0 {
			without++
			if want := render.StripFramework(a.Body, render.PageToken(a.Body)); a.Clean() != want {
				t.Errorf("%s: Clean %q, want %q", path, a.Clean(), want)
			}
		}
	}
	if without == 0 {
		t.Error("no page without a table to compare")
	}
}
