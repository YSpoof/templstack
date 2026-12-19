package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Memory is a page signal as the storage kinds are
// (memory-state-shared-by-a-document): a page's view declares it with
// b.stored("m", ...) and renders initial, at page level and in a component
// it calls, under a constant or a computed key; a handler sets it, a block
// and a Derived read it; declared inside a block it stops the page:
// testdata/memorystate/views.js.golden.
func TestMemoryViews(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/memorystate"); err != nil {
		t.Fatal(err)
	}
	stops := map[string]string{}
	for key, v := range g.Verdicts() {
		stops[key[strings.LastIndexByte(key, '.')+1:]] = v.Stop
	}
	for _, page := range []string{"Tracks", "Album", "Seen"} {
		if stops[page] != "" {
			t.Errorf("%s: stop %q", page, stops[page])
		}
	}
	if want := "declares Memory inside a block, which renders again in the browser: declare it at page level"; !strings.Contains(stops["Stopped"], want) {
		t.Errorf("Stopped: stop %q, want %q", stops["Stopped"], want)
	}
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n(" + g.views[key].reads + ");\n\n")
	}
	golden(t, "testdata/memorystate/views.js.golden", b.String())
}

// A constant key of Memory outside the storage key rule is an error at the
// key, as for LocalStorage and SessionStorage (queries), naming the part of
// the rule the key breaks.
func TestMemoryKeyRule(t *testing.T) {
	got := errorLines(t, "testdata/memorykeys")
	const rule = " of Memory is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack"
	want := `page.templ:9:22: the key "templstack:x"` + rule + `: it starts with "templstack"` + "\n" +
		`page.templ:10:22: the key "a b"` + rule + `: it holds " "` + "\n"
	if got != want {
		t.Errorf("errors:\n%s\nwant:\n%s", got, want)
	}
}
