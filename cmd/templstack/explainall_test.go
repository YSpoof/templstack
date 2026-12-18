package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// collecting generates the trees under roots in memory with every stop
// collected (templgen.Generator.CollectStops).
func collecting(t *testing.T, roots ...string) *command {
	t.Helper()
	gen := templgen.NewRun()
	gen.CollectStops()
	c, _, _, failure := inMemoryWith(gen, roots...)
	if failure != "" {
		t.Fatal(failure)
	}
	return c
}

// templstack generate -explain=all lists every stop of each page, in text
// and as JSON: testdata/explainall.golden, testdata/explainall_json.golden.
func TestExplainAll(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/pageviews", "internal/templgen/testdata/allstops")
	var text, js bytes.Buffer
	c.explainAll(&text, false)
	c.explainAll(&js, true)
	checkGolden(t, "testdata/explainall.golden", text.Bytes())
	checkGolden(t, "testdata/explainall_json.golden", js.Bytes())
}

// A page that declares a derived value over a resource navigates in the
// browser, the value shown or not: the read is among its view's reads, not
// a reason to navigate through the server: testdata/explainall_derived.golden.
func TestExplainAllDerivedReads(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/derivedreads")
	var out bytes.Buffer
	c.explainAll(&out, false)
	checkGolden(t, "testdata/explainall_derived.golden", out.Bytes())
}

// A page with three stops of its own lists them, then the stops of the
// component of another package it calls below that call, and the component
// of another file, which calls the same component again, without repeating
// its stops.
func TestExplainAllFollowsComponents(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/allstops")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/allstops"
	var got []string
	for _, s := range c.gen.Stops(pkg + ".Mixed") {
		got = append(got, fmt.Sprintf("%s %s:%d:%d %s", s.Class, filepath.Base(s.File), s.Line, s.Col, strings.Join(s.Under, ">")))
	}
	want := []string{
		"stmt app.templ:29:5 ",
		"classItem app.templ:30:13 ",
		"fail app.templ:31:3 ",
		"callee app.templ:32:3 ",
		"stmt card.templ:5:5 " + pkg + "/widgets.Card",
		"styleExpr card.templ:6:6 " + pkg + "/widgets.Card",
		"callee app.templ:33:3 ",
		"callee other.templ:8:3 " + pkg + ".Other",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A marked page lists every stop reachable through its calls, as a page
// that is not marked does: the components of another package it calls,
// also inside the children of a call that stops (a //templstack:server
// component), and the two stops of the component they call in turn, one
// of them an options struct built away from its call:
// testdata/explainall_marked.golden.
func TestExplainAllMarkedCallees(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/markedcallees")
	var out bytes.Buffer
	c.explainAll(&out, false)
	checkGolden(t, "testdata/explainall_marked.golden", out.Bytes())
}

// Every stop of each page of the examples: a construct that starts or
// stops keeping pages from a view changes testdata/examples_explainall.golden.
func TestExamplesExplainAll(t *testing.T) {
	c := collecting(t, "examples")
	var out bytes.Buffer
	c.explainAll(&out, false)
	checkGolden(t, "testdata/examples_explainall.golden", out.Bytes())
}
