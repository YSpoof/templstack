package blocks_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// edgeCase is a submission shown by a template of formmultipleedges.templ
// and the options each of its selects marks, in order, as selectsMarked
// writes them. again leaves what ui.Again leaves; set the values the
// function sets, by field, after decoding.
type edgeCase struct {
	body  string
	again bool
	set   map[string]any
	want  []string
}

// edges is a template of formmultipleedges.templ and the blocks its page
// holds.
type edges struct {
	name   string
	page   templ.Component
	blocks int
}

// outcome returns the failed submission of the case, nil for none.
func (c edgeCase) outcome(t *testing.T) *render.FormOutcome {
	t.Helper()
	if c.body == "" {
		return nil
	}
	o := choiceOutcome(t, c.body, c.again)
	for field, v := range c.set {
		o.Input.FieldByName(field).Set(reflect.ValueOf(v))
	}
	return o
}

// checkEdges renders the page of e on the server for each case and each
// block of it in the browser, and compares the markup of the blocks and the
// options each select of the page marks with what the case wants: never an
// option selected twice. It returns the server's page of each case.
func checkEdges(t *testing.T, e edges, cases []edgeCase) []string {
	t.Helper()
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	var plan []region
	var pages []string
	var owner []int
	for i, c1 := range cases {
		page, found := outcomePage(t, e.name, e.page, c1.outcome(t))
		if len(found) != e.blocks {
			t.Fatalf("%d blocks in %s, want %d", len(found), e.name, e.blocks)
		}
		for range found {
			owner = append(owner, i)
		}
		plan, pages = append(plan, found...), append(pages, page)
	}
	results := runNode(t, plan)
	for i, r := range plan {
		c1 := cases[owner[i]]
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("%q again %v: the block failed in the browser: %s", c1.body, c1.again, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%q again %v:\nserver  %q\nbrowser %q", c1.body, c1.again, normalized(r.Body), normalized(got.HTML))
		}
	}
	for i, page := range pages {
		c1 := cases[i]
		if twice := selectedTwice.FindString(page); twice != "" {
			t.Errorf("%q again %v: an option selected twice: %s", c1.body, c1.again, twice)
		}
		if marked := selectsMarked(page); !reflect.DeepEqual(marked, c1.want) {
			t.Errorf("%q again %v: the selects mark %q, want %q in %s", c1.body, c1.again, marked, c1.want, page)
		}
	}
	return pages
}

// TestFormMultipleSpellingsCoherence renders FormMultipleSpellings, whose
// selects write multiple as multiple, multiple="multiple", multiple="",
// MULTIPLE and multiple="false" (plainMultiple: the name decides): each is
// a multiple select, marking every text sent, not the first only a single
// select marks, and keeping its author's selected while no outcome shows.
func TestFormMultipleSpellingsCoherence(t *testing.T) {
	same := func(marked string) []string { return []string{marked, marked, marked, marked, marked} }
	bodies := checkEdges(t, edges{"FormMultipleSpellings", view.FormMultipleSpellings(), 1}, []edgeCase{
		{want: same(`["a"]`)},
		{body: "Tags=b&Tags=c", want: same(`["b" "c"]`)},
		{body: "Tags=c&Tags=zz", want: same(`["c"]`)},
		{body: "Tags=", want: same(`[]`)},
		{body: "Yes=true", want: same(`[]`)},
		{body: "Yes=true", again: true, set: map[string]any{"Tags": []string{"b", "c"}}, want: same(`["b" "c"]`)},
	})
	// Each spelling is written as the author wrote it, five selects.
	for _, spelled := range []string{"<select multiple ", `<select multiple="multiple" `, `<select multiple="" `, "<select MULTIPLE ", `<select multiple="false" `} {
		if !strings.Contains(bodies[0], spelled) {
			t.Errorf("no %q in %s", spelled, bodies[0])
		}
	}
}

// TestFormMultipleBlocksCoherence renders FormMultipleBlocks, whose selects
// hold options in an if and a for over state: those inside the block are
// the block's, never marked (render.Context.Marking), and keep the selected
// their author writes after a failure too (MultipleInitialRef), on the
// server and in the browser alike; the options outside it are marked, the
// author's selected given way. A select in a block of its own is rendered
// whole: its options are all marked.
func TestFormMultipleBlocksCoherence(t *testing.T) {
	checkEdges(t, edges{"FormMultipleBlocks", view.FormMultipleBlocks(), 3}, []edgeCase{
		{want: []string{`["a" "c"]`, `["9" "2"]`, `["a" "c"]`}},
		{body: "Tags=b&Tags=c&Tags=d&Nums=0&Nums=1", want: []string{`["b" "c"]`, `["0" "2"]`, `["b" "c" "d"]`}},
		{body: "Tags=a&Tags=d&Nums=3", want: []string{`["a" "c"]`, `["2"]`, `["a" "d"]`}},
		{body: "Yes=true", want: []string{`["c"]`, `["2"]`, `[]`}},
		{body: "Yes=true", again: true, set: map[string]any{"Tags": []string{"a", "d"}, "Nums": []int{0, 3}}, want: []string{`["a" "c"]`, `["0" "2"]`, `["a" "d"]`}},
	})
}

// TestFormMultipleSpreadsCoherence renders FormMultipleSpreads, whose
// disabled comes from a spread, which generation does not see
// (implicitPass.disabled): a select and an option count as enabled, so after
// a failed submission the texts sent decide alone, and the author's selected
// gives way, though the control is written disabled; before one it stays.
// A written disabled would keep it (TestFormMultiplesCoherence). Server and
// browser agree.
func TestFormMultipleSpreadsCoherence(t *testing.T) {
	checkEdges(t, edges{"FormMultipleSpreads", view.FormMultipleSpreads(), 1}, []edgeCase{
		{want: []string{`["a"]`, `["a" "x"]`}},
		{body: "Tags=b", want: []string{`["b"]`, `["b"]`}},
		{body: "Tags=a&Tags=x", want: []string{`["a"]`, `["a" "x"]`}},
		{body: "Yes=true", want: []string{`[]`, `[]`}},
		{body: "Yes=true", again: true, set: map[string]any{"Tags": []string{"b"}}, want: []string{`["b"]`, `["b"]`}},
	})
}

// TestFormMultipleWeightsCoherence renders FormMultipleWeights, a multiple
// select over a []float64 with options 1 and 1.0: values compare as texts.
// A text sent as typed marks the option that writes it, 1.0 only; after
// ui.Again the field's value shows in its shortest form (Format), so 1
// matches value="1" and not value="1.0" (render.FormOutcome.FieldTexts).
func TestFormMultipleWeightsCoherence(t *testing.T) {
	checkEdges(t, edges{"FormMultipleWeights", view.FormMultipleWeights(), 1}, []edgeCase{
		{want: []string{`[]`}},
		{body: "Weights=1.0", want: []string{`["1.0"]`}},
		{body: "Weights=1&Weights=2.5", want: []string{`["1" "2.5"]`}},
		{body: "Weights=1.0", again: true, want: []string{`["1"]`}},
		{body: "Weights=1.0&Weights=2.50", again: true, want: []string{`["1" "2.5"]`}},
		{body: "Yes=true", again: true, set: map[string]any{"Weights": []float64{1, 1.5}}, want: []string{`["1"]`}},
	})
}
