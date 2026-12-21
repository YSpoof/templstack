package templgen

import (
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

// TestRenderKeyParamWarnings generates testdata/renderkeyshapes and reads
// the warnings of warns.templ: a Bind or a BindGroup of a signal parameter,
// or its Set, warns once per render key given to it, naming the key, also
// through a chain of three components (the reason names each); a
// parameter given only States warns nothing. BindAt and BindField take a
// slice or a struct signal, which no key of URL state is.
func TestRenderKeyParamWarnings(t *testing.T) {
	_, warnings := generateIn(t, NewRun(), "testdata/renderkeys/kit", "testdata/renderkeyshapes")
	var got []string
	for _, w := range warnings {
		if strings.HasPrefix(w, "warns.templ:") {
			got = append(got, w[:strings.Index(w, "):")+1])
		}
	}
	want := []string{
		`warns.templ:18:11: s is bound to a field, and URL state "bindParam" (given at warns.templ:13:14) is read where the browser does not follow it (s.Get() in bindsParam)`,
		`warns.templ:29:24: s is bound to a field, and URL state "bindGroupParam" (given at warns.templ:24:15) is read where the browser does not follow it (s.Get() in groupsParam)`,
		`warns.templ:41:30: s.Set changes URL state "twoKeysA" (given at warns.templ:35:13), which this page reads where the browser does not follow it (s.Get() in setsParam)`,
		`warns.templ:41:30: s.Set changes URL state "twoKeysB" (given at warns.templ:36:13), which this page reads where the browser does not follow it (s.Get() in setsParam)`,
		`warns.templ:59:30: s.Set changes URL state "setChain" (given at warns.templ:46:13), which this page reads where the browser does not follow it (s.Get() in setChain3 in setChain2 in setChain1)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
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
	dir, err := os.MkdirTemp("testdata", "inlinekey")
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
