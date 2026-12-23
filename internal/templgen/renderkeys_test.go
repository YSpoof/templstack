package templgen

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestRenderKeys generates the route tree testdata/renderkeys: a key of URL
// state read where the browser does not follow it (a statement, a resource
// read's argument, a component's argument and a signal's initial value
// outside every block, a value a function literal captures) is a render
// key: the server writes its Query call as templstackref.RenderKey(...) and
// the view passes true to $.query; a key read only where the browser
// follows it is not. A Set of a render key warns of nothing: the page is
// rendered again (RenderKey.Writes); a resource read outside every block
// whose argument reads other state warns.
func TestRenderKeys(t *testing.T) {
	files, warnings := generateIn(t, NewRun(), "testdata/renderkeys/kit", "testdata/renderkeys")
	src := string(files["app_templ.go"])
	server := regexp.MustCompile(`templstackref\.RenderKey\((Query|QueryFlag)\(ctx, "(\w+)"`).FindAllStringSubmatch(src, -1)
	var got []string
	for _, m := range server {
		got = append(got, m[1]+" "+m[2])
	}
	if want := []string{"Query page", "Query page", "Query page", "QueryFlag open", "Query q"}; !slices.Equal(got, want) {
		t.Errorf("render keys on the server: %v, want %v", got, want)
	}
	if n := strings.Count(src, "RenderKey("); n != 5 {
		t.Errorf("%d RenderKey calls", n)
	}
	view := regexp.MustCompile(`\$\.query(?:Flag)?\(b, \(\\"(\w+)\\"\)[^;]*, true\);`).FindAllStringSubmatch(src, -1)
	got = nil
	for _, m := range view {
		got = append(got, m[1])
	}
	if want := []string{"page", "page", "page", "open", "q"}; !slices.Equal(got, want) {
		t.Errorf("render keys in the views: %v, want %v", got, want)
	}
	golden(t, "testdata/renderkeys/renderkeys.golden", strings.Join(warnings, "\n")+"\n")
}

// TestRenderKeyUses generates testdata/renderkeys and reads uses.templ's
// keys: a signal given to a component that reads it in a statement,
// directly or through another component, a helper's argument, a method
// value, a value Derived from a key (also through another) read in a
// statement, a read in a block that stops, a key declared with var and a
// function literal called during the render, given to a helper (also by
// name) or called by another literal are render keys; a signal given to a
// component that shows it in a text or to a shard placement, a Derived
// read in a text and a handler's literal, also given to a component or by
// name in a block that stops, are not; a handler's literal also called in
// a statement is. A page's view
// marks the same keys as its server. A field bound to a render key warns
// of nothing (renderkeys.golden).
func TestRenderKeyUses(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/renderkeys/kit", "testdata/renderkeys")
	src := string(files["uses_templ.go"])
	var got []string
	for _, m := range regexp.MustCompile(`templstackref\.RenderKey\(Query\(ctx, "(\w+)"`).FindAllStringSubmatch(src, -1) {
		got = append(got, m[1])
	}
	if want := []string{"pager", "outer", "off", "m", "d", "e", "s", "v", "bq", "c1", "c2", "c4", "c5", "c6", "c9", "sq"}; !slices.Equal(got, want) {
		t.Errorf("render keys on the server: %v, want %v", got, want)
	}
	// docs/migrationrecipes.md 3.3: both keys, and no warning of the file.
	if recipe := string(files["recipe_templ.go"]); strings.Count(recipe, `templstackref.RenderKey(Query(ctx, "r`) != 2 {
		t.Error("the recipe's keys are not both render keys")
	}
	for _, m := range regexp.MustCompile(`\$\.query\(b, \(\\"(\w+)\\"\)[^;]*?(, true)?\);`).FindAllStringSubmatch(src, -1) {
		if (m[2] != "") != slices.Contains(got, m[1]) {
			t.Errorf("the view declares %s with render %v", m[1], m[2] != "")
		}
	}
}

// TestRenderKeyPeek generates testdata/renderkeys and reads peek.templ's
// keys: a key peeked in a State's seed, in a helper's argument there or in
// a Derived (which then follows nothing) is no render key, nor a key peeked
// in the argument of a Peek's receiver, nor the keys of
// a dialog opened by its address that an Effect follows; one also read with
// Get in a statement is, and one read with Get in a Peek's receiver, and so
// is a search's key whose Derived seeds a
// State with Get in a component, whose binding warns of nothing
// (renderkeys.golden). The generator lists each render key with
// the use that makes it one (RenderKeys).
func TestRenderKeyPeek(t *testing.T) {
	g := NewRun()
	files, _ := generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeys")
	src := string(files["peek_templ.go"])
	var got []string
	for _, m := range regexp.MustCompile(`templstackref\.RenderKey\((?:Query|QueryFlag)\(ctx, "(\w+)"`).FindAllStringSubmatch(src, -1) {
		got = append(got, m[1])
	}
	if want := []string{"p2", "p5", "search"}; !slices.Equal(got, want) {
		t.Errorf("render keys on the server: %v, want %v", got, want)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/renderkeys"
	keys := g.RenderKeys()
	var listed []string
	for _, page := range []string{"Peeked", "Dialog", "Search", "PeekSearch"} {
		for _, k := range keys[pkg+"."+page] {
			listed = append(listed, fmt.Sprintf("%s %s %s:%d:%d %s %s:%d:%d", page, k.Key, filepath.Base(k.File), k.Line, k.Col, k.Use, filepath.Base(k.UseFile), k.UseLine, k.UseCol))
		}
	}
	want := []string{
		"Peeked p2 peek.templ:21:11 p2.Get(), a read in a statement peek.templ:26:11",
		"Peeked p5 peek.templ:30:11 p5.Get(), the seed of State s5 peek.templ:33:27",
		"Search search peek.templ:59:10 v.Get() in Results, the seed of State shown, through v, a Derived of it peek.templ:68:25",
	}
	if !slices.Equal(listed, want) {
		t.Errorf("render keys listed:\n%s\nwant\n%s", strings.Join(listed, "\n"), strings.Join(want, "\n"))
	}
}

// TestRenderKeyInline generates testdata/renderkeys and reads inline.templ's
// keys, each written where it is used instead of declared: a key given to a
// component that reads it in a statement, read in a statement, given to a
// helper, to a component of another package or to a struct's field is a
// render key, and so is a presence flag read in a statement: each wrapped on
// the server, listed with its use (RenderKeys), and with a Set through the
// parameter it lands in as its write; one given to a component
// that shows it in a text is not (a Query in markup is refused).
func TestRenderKeyInline(t *testing.T) {
	g := NewRun()
	files, _ := generateIn(t, g, "testdata/renderkeys/kit", "testdata/renderkeys")
	src := string(files["inline_templ.go"])
	var got []string
	for _, m := range regexp.MustCompile(`templstackref\.RenderKey\((?:Query|QueryFlag)\(ctx, "(\w+)"`).FindAllStringSubmatch(src, -1) {
		got = append(got, m[1])
	}
	if want := []string{"step", "read", "helped", "boxed", "fielded", "flagged"}; !slices.Equal(got, want) {
		t.Errorf("render keys on the server: %v, want %v", got, want)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/renderkeys"
	var listed []string
	for _, k := range g.RenderKeys()[pkg+".Inline"] {
		listed = append(listed, fmt.Sprintf("%s %s:%d:%d %s %s:%d:%d", k.Key, filepath.Base(k.File), k.Line, k.Col, k.Use, filepath.Base(k.UseFile), k.UseLine, k.UseCol))
	}
	want := []string{
		"step inline.templ:22:15 step in inlineSteps, a read in a statement inline.templ:37:31",
		`read inline.templ:24:10 Query(ctx, "read", 1).Get(), a read in a statement inline.templ:24:10`,
		`helped inline.templ:25:19 Query(ctx, "helped", 1), an argument of helper offset inline.templ:25:19`,
		"boxed inline.templ:27:17 given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value) inline.templ:27:3",
		`fielded inline.templ:28:28 Query(ctx, "fielded", 1), a read in a statement inline.templ:28:28`,
		`flagged inline.templ:30:13 QueryFlag(ctx, "flagged").Get(), a read in a statement inline.templ:30:13`,
	}
	if !slices.Equal(listed, want) {
		t.Errorf("render keys listed:\n%s\nwant\n%s", strings.Join(listed, "\n"), strings.Join(want, "\n"))
	}
}
