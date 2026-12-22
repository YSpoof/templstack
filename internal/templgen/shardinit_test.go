package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// A shard declared in init (docs/shards.md: its component or a procedure's
// options refer to it) is read from its one assignment among the init's
// top-level statements, whatever else the init does, when its address goes
// only to functions of package ui that take a Refreshable (Refreshes,
// Invalidate, cx.Refresh), and with its options in any order. A name or an
// option that is not a constant stops the view with a message that names
// that part; an assignment inside a structure of the init, by a function
// literal, or an address handed to another function stops it as a
// declaration the generator cannot read. ui.TimeLimit is read as the other
// options: a constant one is the word limit=MS (limit=0 for ui.NoLimit), a
// duration that is not a constant stops the view as ui.Debounce's does.
// Class shardDecl.
func TestShardInit(t *testing.T) {
	stops, classes := gapStops(t, "testdata/shardinit")
	const decl = "places the shard %[1]s, whose declaration the generator cannot read: declare it in its package as var %[1]s = ui.NewShardN(\"name\", Component, options), each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:%[2]d:3)"
	want := map[string]string{
		"Listed":   "",
		"Board":    "",
		"Named":    "places the shard named, whose name the generator cannot read: nameOf(count) is not a constant; give ui.NewShardN a constant string (at pages.templ:28:3)",
		"Slowly":   "places the shard slowly, whose option the generator cannot read: ui.Debounce(delay); each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:35:3)",
		"Optioned": "places the shard optioned, whose option the generator cannot read: steady(); each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:42:3)",
		"Nested":   fmt.Sprintf(decl, "nested", 49),
		"Handed":   fmt.Sprintf(decl, "handed", 56),
		"Late":     fmt.Sprintf(decl, "late", 63),
		"Limited":  "",
		"Lifted":   "",
		"Unbound":  "places the shard unbound, whose option the generator cannot read: ui.TimeLimit(delay); each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations (at pages.templ:84:3)",
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d: %v", len(stops), len(want), stops)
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
	if _, _, err := g.Package("testdata/shardinit"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/shardinit."
	for component, island := range map[string]string{
		"Listed":  `o += b.island("defer", ["shardinit.list", "debounce=300", "live"], [], null);`,
		"Board":   `o += b.island("component", ["shardinit.board", "debounce=300", "every=2000"], [], null);`,
		"Limited": `o += b.island("defer", ["shardinit.limited", "every=2000", "limit=300", "live"], [], null);`,
		"Lifted":  `o += b.island("defer", ["shardinit.lifted", "limit=0"], [], null);`,
	} {
		if source := g.views[pkg+component].source; !strings.Contains(source, island) {
			t.Errorf("%s: view without %s:\n%s", component, island, source)
		}
	}
}
