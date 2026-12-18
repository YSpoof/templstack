package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// A shard or a server event set in a func init is read from its one
// assignment of one call (declaredCall), which a tuple of calls gives each
// of its variables; := declares a local and leaves the package variable
// unset, a call of two values gives none its own call, and += assigns it
// again: each of those stops the view, as an unreadable declaration does.
func TestHandlesSetInInit(t *testing.T) {
	stops, classes := gapStops(t, "testdata/initassign")
	shard := func(name string, line int) string {
		return fmt.Sprintf(stopShardDecl+" (at pages.templ:%d:3)", name, name, line)
	}
	event := func(name string, line int) string {
		return fmt.Sprintf(stopEventName+" (at pages.templ:%d:7)", name, name, line)
	}
	want := map[string]struct{ stop, classes string }{
		"ShardLocal": {shard("shardLocal", 15), "shardDecl"},
		"ShardTuple": {"", ""},
		"ShardPair":  {shard("shardQ", 25), "shardDecl"},
		"EventLocal": {event("eventLocal", 31), "eventName"},
		"EventTuple": {"", ""},
		"EventPair":  {event("eventQ", 43), "eventName"},
		"EventPlus":  {event("eventPlus", 49), "eventName"},
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d: %v", len(stops), len(want), stops)
	}
	for name, w := range want {
		if stops[name] != w.stop || strings.Join(classes[name], ",") != w.classes {
			t.Errorf("%s: stop %q %v\nwant %q [%s]", name, stops[name], classes[name], w.stop, w.classes)
		}
	}
	g := New()
	if _, _, err := g.Package("testdata/initassign"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/initassign."
	for page, read := range map[string]string{"ShardTuple": `"initassign.two"`, "EventTuple": `"initassign:two/server"`} {
		if v, ok := g.views[pkg+page]; !ok || !strings.Contains(v.source, read) {
			t.Errorf("%s: view without %s: %+v", page, read, v)
		}
	}
}
