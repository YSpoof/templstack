package templgen

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ/parser/v2"
)

// The page check judges every template marked //templstack:page by its
// parameters first: string, int, []string and *string travel; the verdicts of a
// tree's pages, with the route's part, are pinned by templstack generate
// -explain (cmd/templstack TestExplain).
func TestPageParamTypes(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/pageparams"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/pageparams."
	file, _ := filepath.Abs("testdata/pageparams/params.templ")
	want := map[string]Verdict{
		pkg + "Plain":    {Component: pkg + "Plain", File: file, Line: 9, Col: 1},
		pkg + "Float":    {Component: pkg + "Float", Stop: "parameter x has type float64; a view takes string, int, []string or *string (at params.templ:16:13)", File: file, Line: 16, Col: 1},
		pkg + "Named":    {Component: pkg + "Named", Stop: "parameter s has type Slug; a view takes string, int, []string or *string (at params.templ:23:13)", File: file, Line: 23, Col: 1},
		pkg + "Optional": {Component: pkg + "Optional", Stop: "parameter n is optional (*int): a view's optional parameter has type *string (at params.templ:30:16)", File: file, Line: 30, Col: 1},
		pkg + "Lang":     {Component: pkg + "Lang", File: file, Line: 50, Col: 1},
		pkg + "OptionalCode": {Component: pkg + "OptionalCode", Stop: "parameter c has type *Code, whose UnmarshalText runs only on the server (at params.templ:59:20)",
			File: file, Line: 59, Col: 1},
	}
	if got := g.Verdicts(); !reflect.DeepEqual(got, want) {
		t.Errorf("verdicts\n%v\nwant\n%v", got, want)
	}
}

// A defect of the view builder on a construct only pages reach stops that
// page, naming the defect, instead of failing templstack generate.
func TestPageBuilderDefectStopsThePage(t *testing.T) {
	old := buildPage
	buildPage = func(bb *blockBuilder, h *parser.HTMLTemplate) *blockStop { panic("templgen: a defect") }
	t.Cleanup(func() { buildPage = old })
	g := New()
	if _, _, err := g.Package("testdata/pageparams"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/pageparams."
	got := g.Verdicts()[pkg+"Plain"].Stop
	if want := "the view builder failed here (a defect: please report): templgen: a defect (at params.templ:"; !strings.HasPrefix(got, want) {
		t.Errorf("stop %q, want %q...", got, want)
	}
}
