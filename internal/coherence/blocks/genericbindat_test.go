package blocks_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/ui"
)

// genericRowsLines, genericRowsTags and genericRowsScores are the rows of
// the GenericRows steps.
var (
	genericRowsLines  = []view.Line{{Key: 1, Note: "a", Qty: 2}, {Key: -3, Note: "<b>", Done: true}}
	genericRowsTags   = []view.Tag{{Key: "k", Label: "x"}, {Key: "z&", Label: ""}}
	genericRowsScores = []view.Score{{Key: 4, Note: 9}}
)

// The GenericRows steps (cases_genericbindat.templ): one generic component
// binds fields of three row types, by an int and by a string key, a field
// named Note a string in one and an int in another; a second binds a bool
// as a checkbox. The first render is the server's; an edit of a line's
// field, a tag's field, a line's checkbox and a score's note, and the rows
// reordered, render as the server renders the rows edited; the wire
// carries an int as a string. GenericRowsEmpty starts with no rows, which
// arrive later and are edited, beside inputs by a key no row has: the
// browser takes each field's kind from the signal's type, not from a row.
func init() {
	edited := []view.Line{{Key: 1, Note: "typed", Qty: 7}, {Key: -3, Note: "<b>", Done: true}}
	checked := []view.Line{{Key: 1, Note: "typed", Qty: 7, Done: true}, {Key: -3, Note: "<b>", Done: true}}
	relabeled := []view.Tag{{Key: "k", Label: "y"}, {Key: "z&", Label: ""}}
	rescored := []view.Score{{Key: 4, Note: -12}}
	stepCases["GenericRows"] = []step{
		{server: view.GenericRows(genericRowsLines, genericRowsTags, genericRowsScores)},
		{do: []action{model(0, `[{"Key":"1","Note":"typed","Qty":"7","Done":false},{"Key":"-3","Note":"<b>","Qty":"0","Done":true}]`)},
			server: view.GenericRows(edited, genericRowsTags, genericRowsScores), same: true},
		{do: []action{model(6, mustJSON(relabeled))}, server: view.GenericRows(edited, relabeled, genericRowsScores), same: true},
		{do: []action{model(2, `[{"Key":"1","Note":"typed","Qty":"7","Done":true},{"Key":"-3","Note":"<b>","Qty":"0","Done":true}]`)},
			server: view.GenericRows(checked, relabeled, genericRowsScores), same: true},
		{do: []action{model(8, `[{"Key":"4","Note":"-12"}]`)}, server: view.GenericRows(checked, relabeled, rescored), same: true},
		{do: []action{model(0, `[{"Key":"-3","Note":"<b>","Qty":"0","Done":true},{"Key":"1","Note":"typed","Qty":"7","Done":true}]`)},
			server: view.GenericRows(reversed(checked), relabeled, rescored), same: true},
	}
	stepCases["GenericRowsEmpty"] = []step{
		{server: view.GenericRowsEmpty(nil, nil)},
		{do: []action{capture(0, `[{"Key":"1","Note":"a","Qty":"2","Done":false}]`), capture(1, `[{"Key":"4","Note":"9"}]`)},
			server: view.GenericRowsEmpty(genericRowsLines[:1], genericRowsScores)},
		{do: []action{model(5, `[{"Key":"1","Note":"a","Qty":"2","Done":true}]`), model(6, `[{"Key":"4","Note":"-12"}]`)},
			server: view.GenericRowsEmpty([]view.Line{{Key: 1, Note: "a", Qty: 2, Done: true}}, rescored)},
	}
}

// A field's name the generator does not follow through the generic
// component is checked when the template renders: a field of the row
// renders, another panics, naming the row's type and the field.
func TestGenericRowsNamedAtRender(t *testing.T) {
	renderNamed := func(field string) (html string, panicked any) {
		defer func() { panicked = recover() }()
		var b bytes.Buffer
		if err := view.GenericRowsNamed(genericRowsLines, field).Render(ui.NewContext(context.Background()), &b); err != nil {
			t.Fatal(err)
		}
		return b.String(), nil
	}
	if html, p := renderNamed("Qty"); p != nil || !bytes.Contains([]byte(html), []byte(`value="2"`)) {
		t.Errorf("Qty: %q, panic %v", html, p)
	}
	const want = `rx.BindAt: view.Line has no field "Nope"`
	if _, p := renderNamed("Nope"); p != want {
		t.Errorf("Nope: panic %v, want %q", p, want)
	}
}
