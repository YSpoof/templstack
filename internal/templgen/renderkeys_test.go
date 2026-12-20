package templgen

import (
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
// follows it is not. A Set of a render key warns, and so does a resource
// read outside every block whose argument reads other state.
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
// (renderkeys.golden).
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
