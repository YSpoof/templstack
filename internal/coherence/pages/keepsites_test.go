package pages_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"regexp"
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
	t.Cleanup(render.SwitchKeepState(true))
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
// a type switch unknown, as under an if; the rows' unknown; the two a
// component written in Go renders, unknown though it is given no data: what
// it renders, and how often, is not known where it is called; a shard's own
// State left out (its scope is the shard's); the component's at the top
// level keepable.
func TestKeepServerEntries(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	t.Cleanup(render.SwitchKeepState(true))
	// top, made, fromGo, keepBox in the case, two rows, keepFeed's two
	// keepCards, keepBox.
	if got, want := keepMarks(t, "/keepserver?page=2"), "k"+"--"+"-"+"--"+"--"+"k"; got != want {
		t.Errorf("member k: %s, want %s", got, want)
	}
}

// memberK is member k at the end of a table.
var memberK = regexp.MustCompile(`,"k":\[.*?\]\]\}-->`)

// With render.KeepState off, as in every release, a page that has a render
// key and States writes neither member k nor the script element's mark:
// its bytes are those it wrote before the feature; on, it differs by those
// two alone.
func TestKeepStateOff(t *testing.T) {
	page := func(on bool) string {
		t.Cleanup(render.SwitchKeepState(on))
		doc := get(t, view.Handler(), "/keepsites?page=2")
		return strings.ReplaceAll(doc, render.PageToken(doc), "TOKEN")
	}
	off, on := page(false), page(true)
	if strings.Contains(off, `"k":`) || strings.Contains(off, "data-templstack-keepstate") {
		t.Errorf("off: member k or the mark in %s", off)
	}
	if !strings.Contains(on, `,"k":[[`) || !strings.Contains(on, " data-templstack-keepstate") {
		t.Errorf("on: no member k or no mark in %s", on)
	}
	if stripped := memberK.ReplaceAllString(strings.ReplaceAll(on, " data-templstack-keepstate", ""), "}-->"); stripped != off {
		t.Errorf("on, without member k and the mark:\n%s\noff:\n%s", on, off)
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
	t.Cleanup(render.SwitchKeepState(true))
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
