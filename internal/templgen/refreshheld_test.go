package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// The address of a shard set in init handed to cx.Refresh, whose
// arguments are ui.Refreshable and only read (refreshableArgs), alone or
// among other arguments, leaves its one assignment readable; handed to
// any other function, which may assign it, it stops the view.
func TestShardAddressRefreshed(t *testing.T) {
	stops, classes := gapStops(t, "testdata/refreshheld")
	want := map[string]struct{ stop, classes string }{
		"Alone": {"", ""},
		"Among": {"", ""},
		"Kept":  {fmt.Sprintf(stopShardDecl+" (at pages.templ:20:3)", "kept", "kept"), "shardDecl"},
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d: %v", len(stops), len(want), stops)
	}
	for name, w := range want {
		if stops[name] != w.stop || strings.Join(classes[name], ",") != w.classes {
			t.Errorf("%s: stop %q %v\nwant %q [%s]", name, stops[name], classes[name], w.stop, w.classes)
		}
	}
}
