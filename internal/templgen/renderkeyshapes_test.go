package templgen

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestRenderKeyShapes pins, per shape a key of URL state can be written and
// used in, whether it is a render key and the first words of the reason
// -explain gives, written here by hand (testdata/renderkeyshapes: one page
// per shape, its key named after it). The server's RenderKey around the
// call, the view's $.query with true and RenderKeys must all say so. A
// Query in a handler's literal is refused (calling Query is not supported
// in a reactive expression): no shape.
func TestRenderKeyShapes(t *testing.T) {
	g := NewRun()
	files, _ := generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeyshapes")
	src := string(files["shapes_templ.go"])
	rows := []struct{ key, reason string }{ // reason "": no render key
		{"declMarkup", ""},
		{"declStatement", "q.Get(), a read in a statement"},
		{"seedGet", "q.Get(), the seed of State s"},
		{"seedPeek", ""},
		{"inlineMarkup", ""},
		{"inlineStatement", "s.Get() in reads, a read in a statement"},
		{"otherPackage", "given to kit.SearchBox, which the generator does not read"},
		{"methodTemplate", "given to thing{}.Show, which the generator does not read"},
		{"goFunction", "given to goShow, which the generator does not read"},
		{"structField", `Query(ctx, "structField", ""), a read in a statement`},
		{"helperArgument", `Query(ctx, "helperArgument", ""), an argument of helper length`},
		{"getInArgument", `Query(ctx, "getInArgument", "").Get(), an argument of component plain`},
		{"children", "s.Get() in reads, a read in a statement"},
		{"funcLiteral", "(func() string literal)(), a read in a statement"},
		// a block that declares a Query stops: there is no translating
		// form (pagestate.go stopDeclaredBlock)
		{"declaredInABlock", "a read in a block that stops"},
		{"blockRead", ""},
		{"blockStops", "a read in a block that stops"},
		{"twoCallSites", "s.Get() in readsTwice, a read in a statement"},
		{"chain", "s.Get() in chain3 in chain2 in chain1, a read in a statement"},
		{"assigned", ""},
		{"assignedRead", "q.Get(), a read in a statement"},
		{"bare", ""},
		{"cycleFirst", "s.Get() in cycleC in cycleA, a read in a statement"},
		{"cycleThroughB", "s.Get() in cycleC in cycleA in cycleB, a read in a statement"},
	}
	listed := map[string]string{}
	for _, keys := range g.RenderKeys() {
		for _, k := range keys {
			listed[k.Key] = k.Use
		}
	}
	for _, row := range rows {
		server := regexp.MustCompile(`RenderKey\((Query|QueryFlag)\(ctx, "` + row.key + `"`).MatchString(src)
		view := regexp.MustCompile(`\$\.query\(b, \(\\"` + row.key + `\\"\)[^;]*, true\);`).MatchString(src)
		use, ok := listed[row.key]
		switch {
		case row.reason == "" && (server || view || ok):
			t.Errorf("%s: a render key (server %v, view %v, listed %q), want none", row.key, server, view, use)
		case row.reason != "" && (!server || !ok || !strings.HasPrefix(use, row.reason)):
			t.Errorf("%s: server %v, listed %v %q; want a render key: %s…", row.key, server, ok, use, row.reason)
		}
	}
}

// TestRenderKeyParamWrites generates testdata/renderkeyshapes and reads the
// writes of warns.templ's keys: a Bind or a BindGroup of a signal
// parameter, or its Set, is a write of each render key given to it, also
// through a chain of three components, and warns of nothing; a parameter
// given only States writes no key. BindAt and BindField take a slice or a
// struct signal, which no key of URL state is.
func TestRenderKeyParamWrites(t *testing.T) {
	g := NewRun()
	_, warnings := generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeyshapes")
	for _, w := range warnings {
		if strings.HasPrefix(w, "warns.templ:") {
			t.Errorf("warns: %s", w)
		}
	}
	got := map[string][]string{}
	for _, keys := range g.RenderKeys() {
		for _, k := range keys {
			if filepath.Base(k.File) == "warns.templ" && k.Key != "choices" && k.Key != "ticked" { // TestRenderKeyFieldWrites
				if k.InLayout {
					t.Errorf("%s: no layout renders it", k.Key)
				}
				got[k.Key] = writesText("testdata/renderkeyshapes", k)
			}
		}
	}
	want := map[string][]string{
		"bindParam":      {"warns.templ:18:11: Bind(s)"},
		"bindGroupParam": {`warns.templ:29:24: BindGroup(s, "a")`},
		"twoKeysA":       {"warns.templ:41:30: s.Set"},
		"twoKeysB":       {"warns.templ:41:30: s.Set"},
		"setChain":       {"warns.templ:59:30: s.Set"},
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("writes %v, want %v", got, want)
	}
}

// TestRenderKeyFieldWrites generates testdata/renderkeyshapes and reads how
// each field of Choices (warns.templ) writes its key: a select, a radio
// button and a checkbox once per choice, which take no Lazy; a search box
// and a textarea as the visitor types; one with Lazy holds back already.
func TestRenderKeyFieldWrites(t *testing.T) {
	g := NewRun()
	generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeyshapes")
	var got []string
	for _, keys := range g.RenderKeys() {
		for _, k := range keys {
			if k.Key != "choices" && k.Key != "ticked" {
				continue
			}
			for _, w := range k.Writes {
				got = append(got, fmt.Sprintf("%s %s typed %t chosen %t", k.Key, w.Write, w.Typed, w.Chosen))
			}
		}
	}
	want := []string{
		"choices Bind(c) typed false chosen true",
		`choices BindGroup(c, "x") typed false chosen true`,
		"choices Bind(c) typed true chosen false",
		"choices Bind(c) typed true chosen false",
		"choices Bind(c, Lazy) typed false chosen false",
		"ticked Bind(b) typed false chosen true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("writes:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The advice of a render key: the way out of a State's seed, also through a
// Derived, with the read's own Peek; what a component the generator does
// not read costs; none for a plain read, whose use says it all.
func TestRenderKeyAdvice(t *testing.T) {
	g := NewRun()
	generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeyshapes")
	advice := map[string]string{}
	for _, keys := range g.RenderKeys() {
		for _, k := range keys {
			advice[k.Key] = k.Advice
		}
	}
	for key, want := range map[string]string{"seedGet": "seed it with q.Peek()", "otherPackage": "the generator does not read that component", "methodTemplate": "the generator does not read that component"} {
		if !strings.Contains(advice[key], want) {
			t.Errorf("%s: advice %q, want %q in it", key, advice[key], want)
		}
	}
	if advice["declStatement"] != "" {
		t.Errorf("declStatement: advice %q, want none", advice["declStatement"])
	}
}

// A Query written inline with a key that is no constant is refused, as a
// declared one is.
func TestRenderKeyInlineKeyConstant(t *testing.T) {
	const src = `package inlinekey

import . "github.com/yspoof/templstack/rx"

templ Page(key string) {
	@shows(Query(ctx, key, ""))
}

templ shows(s Signal[string]) {
	<p>{ s.Get() }</p>
}
`
	dir, err := os.MkdirTemp("testdata", "tmpinlinekey")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(dir)
	_, _, err = New().Package(abs)
	if want := `page.templ:6:20: the key of Query has to be a constant of type string, such as "q"`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error %v, want %s", err, want)
	}
}
