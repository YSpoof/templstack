package templgen

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A handle's declaration is read from var NAME = rx.NewMemoryState(KEY, INITIAL)
// and from the one assignment of a variable declared without a value among
// the top-level statements of a func init (declaredCall); every other shape
// stops the page with stopStoredRead, the handle as the page wrote it.
// testdata/storedreads has a page for each.
func TestStoredHandleReads(t *testing.T) {
	stops, classes := gapStops(t, "testdata/storedreads")
	read := func(written string, line int) string {
		return fmt.Sprintf(stopStoredRead+" (at pages.templ:%d:5)", written, line)
	}
	want := map[string]struct{ stop, class string }{
		"PlainPage":       {"", ""},
		"InInitPage":      {"", ""},
		"BuiltPage":       {read("Built.Use", 15), "otherStop"},
		"CopiedPage":      {read("Copied.Use", 21), "otherStop"},
		"NestedPage":      {read("Nested.Use", 33), "otherStop"},
		"TwicePage":       {read("Twice.Use", 39), "otherStop"},
		"AddressedPage":   {read("Addressed.Use", 45), "otherStop"},
		"ZeroPage":        {read("Zero.Use", 51), "otherStop"},
		"WrappedPage":     {read("Wrapped.H.Use", 57), "otherStop"},
		"PairPage":        {read("Pair.Use", 63), "otherStop"},
		"CallPage":        {read("get().Use", 69), "otherStop"},
		"LocalPage":       {"declares NewMemoryState (at pages.templ:75:5)", "declared,otherStop"},
		"UsedTwice":       {"", ""},
		"UsedTwiceDirect": {"", ""},
	}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d: %v", len(stops), len(want), stops)
	}
	for page, w := range want {
		if got := strings.Join(classes[page], ","); stops[page] != w.stop || got != w.class {
			t.Errorf("%s: stop %q [%s]\nwant %q [%s]", page, stops[page], got, w.stop, w.class)
		}
	}
}

// Use called twice in one template for one handle declares two page signals
// of one key, as the direct call does twice: the view writes the two
// declarations, byte for byte what the direct call's two write, and the
// agreement check sees one key.
func TestStoredUsedTwice(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/storedreads"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/storedreads."
	declarations := func(page string) []string {
		var got []string
		for line := range strings.Lines(g.views[pkg+page].source) {
			if strings.Contains(line, "b.stored(") {
				got = append(got, strings.TrimSpace(line))
			}
		}
		return got
	}
	handle, direct := declarations("UsedTwice"), declarations("UsedTwiceDirect")
	want := []string{
		`const v_a = b.stored("m", ("storedreads:plain"), "t", (""));`,
		`const v_b = b.stored("m", ("storedreads:plain"), "t", (""));`,
	}
	if strings.Join(handle, "\n") != strings.Join(want, "\n") || strings.Join(direct, "\n") != strings.Join(want, "\n") {
		t.Errorf("declarations\n%q through the handle\n%q by the direct call\nwant %q", handle, direct, want)
	}
}

// Declarations of one key whose struct literals have equal values agree
// where their source differs in being positional against keyed, or in
// writing or leaving out zero fields (testdata/storedorder).
func TestStoredAgreementComparesValues(t *testing.T) {
	if _, _, err := New().Package("testdata/storedorder"); err != nil {
		t.Fatalf("equal values disagree:\n%v", err)
	}
}

// generateTrees generates the packages of testdata/storedtrees under sub, in
// order, by one run, and returns the run and the errors of the last one.
func generateTrees(t *testing.T, subs ...string) (*Generator, []string) {
	t.Helper()
	g := NewRun()
	for i, sub := range subs {
		files, _, err := g.Package("testdata/storedtrees/" + sub)
		if i == len(subs)-1 {
			if err == nil {
				return g, nil
			}
			return g, listErrors(t, err)
		}
		if err != nil {
			t.Fatalf("%s: %v", sub, err)
		}
		abs, _ := filepath.Abs("testdata/storedtrees/" + sub)
		if err := g.Provide(abs, files); err != nil {
			t.Fatal(err)
		}
	}
	return g, nil
}

// A handle used by the layout of one route tree and a page of another tree
// of the module is one declaration of its key: generated one after the
// other by one run, neither is an error, and the page has a view
// (testdata/storedtrees).
func TestStoredHandleAcrossRouteTrees(t *testing.T) {
	g, errs := generateTrees(t, "kit", "treea", "treeb")
	if len(errs) > 0 {
		t.Fatalf("errors %q", errs)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/storedtrees/"
	for _, page := range []string{"treea.Home", "treeb.Page"} {
		if v, ok := g.Verdicts()[pkg+page]; !ok || v.Stop != "" {
			t.Errorf("%s: %+v (found %t)", page, v, ok)
		}
	}
	if v := g.views[pkg+"treeb.Page"]; !strings.Contains(v.source, `b.stored("m", ("storedtrees:playing"), "t", (""))`) {
		t.Errorf("view %+v", v)
	}
}

// A direct declaration of the handle's key with another initial value, in a
// page of a third tree, is an error whichever of the trees is generated
// first: at the later declaration, naming the earlier.
func TestStoredHandleDisagreesAcrossRouteTrees(t *testing.T) {
	const where = "internal/templgen/testdata/storedtrees/"
	for _, c := range []struct {
		subs []string
		want string
	}{
		{[]string{"kit", "treea", "treeb", "treec"},
			`page.templ:11:16: Memory key "storedtrees:playing" declared here with another type or initial value than at ` + where + `kit/kit.go:7:15; every declaration of a key must agree, in every page of the module`},
		{[]string{"kit", "treec", "treea"},
			`app.templ:12:18: Memory key "storedtrees:playing" declared here with another type or initial value than at ` + where + `treec/page.templ:11:16; every declaration of a key must agree, in every page of the module`},
	} {
		_, got := generateTrees(t, c.subs...)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%v: errors\n%q\nwant\n%q", c.subs, got, c.want)
		}
	}
}

// A handle of another module is no declaration the generator reads, as no
// package of another module is: the page stops with stopStoredRead, though
// the handle is declared as the rule asks. The go command resolves the
// other module from the application's root, the working directory
// (testdata/storedmod).
func TestStoredHandleOtherModule(t *testing.T) {
	app, _ := filepath.Abs("testdata/storedmod/app")
	t.Chdir(app)
	g := New()
	g.CollectStops()
	if _, _, err := g.Package(filepath.Join(app, "page")); err != nil {
		t.Fatal(err)
	}
	var got []string
	for component, v := range g.Verdicts() {
		got = append(got, component[strings.LastIndexByte(component, '.')+1:]+": "+v.Stop)
	}
	want := []string{"Shared: " + fmt.Sprintf(stopStoredRead, "widgets.Playing.Use") + " (at page.templ:9:5)"}
	if !slices.Equal(got, want) {
		t.Errorf("verdicts %q, want %q", got, want)
	}
}
