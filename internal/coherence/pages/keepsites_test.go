package pages_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
)

// keepMarks returns, for each entry of member k of the page at path, in
// render order, "k" for a keepable State (KEYS a list) and "-" for an
// unknown one (KEYS null).
func keepMarks(t *testing.T, path string) string {
	t.Helper()
	doc := get(t, view.Handler(), path)
	var marks strings.Builder
	for _, m := range tableRe.FindAllStringSubmatch(doc, -1) {
		var members struct {
			K [][]jsontext.Value `json:"k"`
		}
		if err := json.Unmarshal([]byte(m[2]), &members); err != nil || members.K == nil {
			continue
		}
		for _, entry := range members.K {
			if string(entry[3]) == "null" {
				marks.WriteString("-")
			} else {
				marks.WriteString("k")
			}
		}
		return marks.String()
	}
	t.Fatalf("%s: no member k in %s", path, doc)
	return ""
}

// The States of KeepSites (keepsites.templ), whose view lists the same
// (TestPagesCoherence): the two at the top level keepable; every State
// made under an if, an else if, an else, a for and a switch, its own, a
// component's, a component value's, the children's, unknown; then the
// top level's children and component keepable, and its component value's
// unknown: what a value renders is not known where it is rendered; then a
// component given data, unknown, with its children's State keepable, one
// given a signal whole and one given a constant, keepable.
func TestKeepSitesEntries(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	// top, fromPage; if: inIf, keepBox, inIfValue, inIfChildren; else:
	// inElse, inElseValue, inElseChildren; two rows: inRow, keepBox,
	// inRowValue, inRowChildren each; case 0: inCase, keepBox,
	// inCaseValue; inChildren, value, keepBox; keepCard(n)'s shut,
	// inCardChildren, keepToggle's own, keepCard("fixed")'s shut.
	if got, want := keepMarks(t, "/keepsites?page=2"), "kk"+"----"+"---"+"--------"+"---"+"k-k"+"-kkk"; got != want {
		t.Errorf("member k: %s, want %s", got, want)
	}
}

// The States of KeepServer (keepserver.templ), which the server alone
// renders: the top level's State keepable; those Go functions make, of
// the .templ file and of a .go file, unknown; the component's in a case of
// a type switch unknown, as under an if; the rows' unknown; the one a
// function literal that captured ctx renders for data, unknown: what it
// renders is not known where it is called; the two a
// component written in Go renders, unknown though it is given no data: what
// it renders, and how often, is not known where it is called; a shard's own
// State left out (its scope is the shard's); the component's at the top
// level keepable; the first crumb's keepable, the two after a return in a
// statement unknown; those of a template that loops through a goto, its
// own and its component's twice, unknown; the children's a template
// renders twice through a goto, unknown each time.
func TestKeepServerEntries(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	// top, made, fromGo, keepBox in the case, two rows, card's keepCard,
	// keepFeed's two keepCards, keepBox, three crumbs, keepLoop's own and
	// its keepBox twice, keepRepeat's children twice.
	if got, want := keepMarks(t, "/keepserver?page=2"), "k"+"--"+"-"+"--"+"-"+"--"+"k"+"k--"+"---"+"--"; got != want {
		t.Errorf("member k: %s, want %s", got, want)
	}
}

// keepForms is one row for each form of control flow a template writes, in
// the order KeepForms (keepforms.templ) and KeepFormsServer
// (keepformsserver.templ) hold them, with what member k lists for the
// States its body makes, once or once for each of two rows: its own, a
// component's, a component value's and the children's, all unknown; and
// whether its page has a view, whose list TestPagesCoherence finds equal.
var keepForms = []struct {
	page, form, marks string
	view              bool
}{
	{"/keepforms", "if", "----", true},
	{"/keepforms", "if with a statement before its condition", "----", true},
	{"/keepforms", "else if", "----", true},
	{"/keepforms", "else", "----", true},
	{"/keepforms", "for over a range", "--------", true},
	{"/keepforms", "for of three clauses", "--------", true},
	{"/keepforms", "for with a condition alone", "--------", true},
	{"/keepforms", "switch on a value", "----", true},
	{"/keepforms", "tagless switch, default first", "----", true},
	{"/keepforms", "tagless switch, default between cases", "----", true},
	{"/keepforms", "tagless switch, default last", "----", true},
	{"/keepforms", "tagless switch without default", "----", true},
	// Only a break in a statement ends these loops, which a view cannot
	// run; a type switch keeps a page on the server.
	{"/keepformsserver", "for of three clauses without a condition", "--------", false},
	{"/keepformsserver", "for of nothing", "--------", false},
	{"/keepformsserver", "type switch that binds its value", "----", false},
	{"/keepformsserver", "type switch that binds nothing", "----", false},
}

// The States of KeepForms and KeepFormsServer: the top level's keepable,
// then those of each form of keepForms. A page with a view is among the
// paths TestPagesCoherence compares, so its view lists the same; one
// without has no view.
func TestKeepFormsEntries(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	want, views := map[string]string{}, map[string]bool{}
	for _, f := range keepForms {
		if want[f.page] == "" {
			want[f.page] = "k"
		}
		want[f.page] += f.marks
		views[f.page] = f.view
	}
	for page, marks := range want {
		path := page + "?page=2"
		if got := keepMarks(t, path); got != marks {
			t.Errorf("%s: member k %s, want %s", path, got, marks)
		}
		hasView := false
		for _, m := range tableRe.FindAllStringSubmatch(get(t, view.Handler(), path), -1) {
			hasView = hasView || strings.Contains(m[2], `"v":`)
		}
		if hasView != views[page] || slices.Contains(paths, path) != views[page] {
			t.Errorf("%s: a view %v, compared %v, want %v", path, hasView, slices.Contains(paths, path), views[page])
		}
	}
}
