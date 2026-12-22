package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// A shard placed by a page's view is read from its declaration
// (shardWords, declaredCall): one assignment in the init of another file
// is read, and constant durations give the words in the server's order
// (debounce, every); two assignments, in one init or in two, a shard built
// by a function call, and a Debounce or Every whose duration is not a
// constant (named in the message) stop the view, class shardDecl.
func TestShardDeclarations(t *testing.T) {
	stops, classes := gapStops(t, "testdata/gapsislands")
	const decl = "places the shard %[1]s, whose declaration the generator cannot read: declare it in its package as var %[1]s = ui.NewShardN(\"name\", Component, options), each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:%[2]d:3)"
	const option = "places the shard %s, whose option the generator cannot read: %s; each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:%d:3)"
	want := map[string]string{
		"Once":    "",
		"Steady":  "",
		"Twice":   fmt.Sprintf(decl, "twice", 19),
		"Split":   fmt.Sprintf(decl, "split", 26),
		"Built":   fmt.Sprintf(decl, "built", 33),
		"Slow":    fmt.Sprintf(option, "slow", "ui.Debounce(delay)", 40),
		"Ticking": fmt.Sprintf(option, "ticking", "ui.Every(interval())", 47),
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d", len(stops), len(want))
	}
	for name, stop := range want {
		switch got := stops[name]; {
		case got != stop:
			t.Errorf("%s: stop %q\nwant %q", name, got, stop)
		case stop != "" && strings.Join(classes[name], ",") != "shardDecl":
			t.Errorf("%s: classes %v, want [shardDecl]", name, classes[name])
		}
	}
	g := New()
	if _, _, err := g.Package("testdata/gapsislands"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/gapsislands."
	for component, island := range map[string]string{
		"Once":   `o += b.island("defer", "gapsislands.once", [], null);`,
		"Steady": `o += b.island("component", ["gapsislands.steady", "debounce=250", "every=2000"], [], null);`,
	} {
		if source := g.views[pkg+component].source; !strings.Contains(source, island) {
			t.Errorf("%s: view without %s:\n%s", component, island, source)
		}
	}
}
