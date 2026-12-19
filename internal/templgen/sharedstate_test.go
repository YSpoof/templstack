package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A handle of a storage signal lowers to the direct call
// (testdata/sharedstate/views.js.golden): kit's handle, used by the layout,
// two pages and a component, and one of the page's own package, declare
// the page signal the direct call would, b.stored with the handle's kind,
// key and initial; a Derived, a block, a handler and a component's argument
// read it as they read the direct call's. TwinHandle and TwinDirect write
// the same declaration, byte for byte. Reading the handle otherwise than by
// Use keeps the stop of a value the browser cannot have, and Use inside a
// block the stop of a declaration there.
func TestSharedStateViews(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/sharedstate"); err != nil {
		t.Fatal(err)
	}
	stops := map[string]string{}
	for key, v := range g.Verdicts() {
		stops[key[strings.LastIndexByte(key, '.')+1:]] = v.Stop
	}
	for _, page := range []string{"Tracks", "Album", "Tags", "TwinHandle", "TwinDirect"} {
		if stops[page] != "" {
			t.Errorf("%s: stop %q", page, stops[page])
		}
	}
	for page, want := range map[string]string{
		"Bare":    "selector kit.Playing is not supported in a reactive expression",
		"BareOwn": "capturing seen of type rx.StoredHandle[bool] with the unexported field fn of rx.StoredHandle[bool] is not supported in a reactive expression",
		"Late":    "declares Memory inside a block, which renders again in the browser: declare it at page level",
	} {
		if !strings.Contains(stops[page], want) {
			t.Errorf("%s: stop %q, want %q", page, stops[page], want)
		}
	}
	declaration := func(page string) string {
		for key, v := range g.views {
			if strings.HasSuffix(key, "."+page) {
				for line := range strings.Lines(v.source) {
					if strings.Contains(line, "b.stored(") {
						return line
					}
				}
			}
		}
		return ""
	}
	if h, d := declaration("TwinHandle"), declaration("TwinDirect"); h == "" || h != d {
		t.Errorf("declarations\n%q through the handle\n%q by the direct call", h, d)
	}
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n(" + g.views[key].reads + ");\n\n")
	}
	golden(t, "testdata/sharedstate/views.js.golden", b.String())
}
