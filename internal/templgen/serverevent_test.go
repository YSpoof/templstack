package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// A server event's window handler, on.Window(on.Event(ev, ...)) with ev a
// ui.Event, is written by a view and a block as the server writes it
// (ServerEventRef): the marker of kind w whose event field is the event's
// name with the option server among its options, in the server's order.
// The name is a constant ui.Event or read from the declaration of a
// package variable of the page's package, var ev = ui.NewEvent("name",
// ...) or its one assignment in an init (declaredCall); any other handle
// stops the view, class eventName, with the rewrite.
func TestServerEventHandles(t *testing.T) {
	stops, classes := gapStops(t, "testdata/serverevent")
	const stop = "listens to the server event %s, whose name the generator cannot read: declare it in the page's package as var %s = ui.NewEvent(\"name\", options), with a constant name, or set it so in a func init (at pages.templ:%d:7)"
	want := map[string]string{
		"Arrived":   "",
		"Late":      "",
		"Typed":     "",
		"Made":      fmt.Sprintf(stop, "made", "made", 45),
		"Elsewhere": fmt.Sprintf(stop, "other.Elsewhere", "Elsewhere", 53),
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d: %v", len(stops), len(want), stops)
	}
	for name, stop := range want {
		switch got := stops[name]; {
		case got != stop:
			t.Errorf("%s: stop %q\nwant %q", name, got, stop)
		case stop != "" && strings.Join(classes[name], ",") != "eventName":
			t.Errorf("%s: classes %v, want [eventName]", name, classes[name])
		}
	}
	g := New()
	files, _, err := g.Package("testdata/serverevent")
	if err != nil {
		t.Fatal(err)
	}
	var generated strings.Builder // the blocks' functions are in the tables
	for _, f := range files {
		generated.Write(f)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/serverevent."
	for component, markers := range map[string][]string{
		"Arrived": {`b.on("w", "serverevent:arrived/server", `, `b.on("w", "serverevent:arrived/debounce:300,server", `},
		"Late":    {`b.on("w", "serverevent:late/server", `},
		"Typed":   {`b.on("w", "serverevent:arrived/server", `},
	} {
		v, ok := g.views[pkg+component]
		if !ok {
			t.Errorf("%s: no view", component)
			continue
		}
		for _, m := range markers {
			if !strings.Contains(v.source, m) && !strings.Contains(generated.String(), strings.ReplaceAll(m, `"`, `\"`)) {
				t.Errorf("%s: view or blocks without %s:\n%s", component, m, v.source)
			}
		}
	}
}
