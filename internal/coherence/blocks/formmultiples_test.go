package blocks_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// TestFormMultiplesCoherence renders the FormMultiples case, editable and
// not, on the server and in the browser with each outcome, and compares the
// markup and the options each select marks: an enabled multiple select
// shows exactly the texts shown for its field, a duplicate value twice and
// an option's collapsed text too, none for a field not sent; the selected
// its author writes stays while no outcome shows, on a disabled option, and
// in a disabled select, which shows the texts too; after ui.Again a slice
// set by the function shows, sent or not; a sensitive field's keeps its
// author's and marks nothing; a select whose multiple a condition writes is
// not marked; an option a component makes keeps its author's selected, in
// a single select too.
func TestFormMultiplesCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	againB := func() *render.FormOutcome {
		o := choiceOutcome(t, "Yes=true", true)
		o.Input.FieldByName("Tags").Set(reflect.ValueOf([]string{"b"}))
		return o
	}
	// The selects, in order: Tags enabled, disabled, disabled unless
	// editable, multiple?={ editable }, if editable { multiple }; Secret;
	// Plan, single.
	for _, c := range []struct {
		name string
		o    func() *render.FormOutcome
		want []string
	}{
		{"none", nil, []string{`["a" "x" "f"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
		{"Yes=true", func() *render.FormOutcome { return choiceOutcome(t, "Yes=true", false) }, []string{`["x" "f"]`, `["a"]`, `[]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
		{"Tags=b", func() *render.FormOutcome { return choiceOutcome(t, "Tags=b", false) }, []string{`["b" "b" "x" "f"]`, `["a" "b"]`, `["b"]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
		{"Tags=", func() *render.FormOutcome { return choiceOutcome(t, "Tags=", false) }, []string{`["" "x" "f"]`, `["a"]`, `[]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
		{"Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b", func() *render.FormOutcome { return choiceOutcome(t, "Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b", false) }, []string{`["a" "c d" "x" "e" "f"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["e" "f"]`}},
		{"Tags=a&Tags=x", func() *render.FormOutcome { return choiceOutcome(t, "Tags=a&Tags=x", false) }, []string{`["a" "x" "f"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
		{"again Tags=[b] not sent", againB, []string{`["b" "b" "x" "f"]`, `["a" "b"]`, `["b"]`, `["a"]`, `["a"]`, `["a"]`, `["f"]`}},
	} {
		for _, editable := range []bool{true, false} {
			var o *render.FormOutcome
			if c.o != nil {
				o = c.o()
			}
			found := outcomeRegions(t, "FormMultiples", view.FormMultiples(view.Settings{Editable: editable}), o)
			if len(found) != 1 {
				t.Fatalf("%d blocks in FormMultiples", len(found))
			}
			got := runNode(t, found)[0]
			switch {
			case got.Error != "":
				t.Errorf("%s editable %v: the block failed in the browser: %s", c.name, editable, got.Error)
			case normalized(got.HTML) != normalized(found[0].Body):
				t.Errorf("%s editable %v:\nserver  %q\nbrowser %q", c.name, editable, normalized(found[0].Body), normalized(got.HTML))
			}
			want := c.want
			if !editable { // the third select is disabled as the second
				want = append([]string{}, c.want...)
				want[2] = want[1]
			}
			if twice := selectedTwice.FindString(found[0].Body); twice != "" {
				t.Errorf("%s editable %v: an option selected twice: %s", c.name, editable, twice)
			}
			if marked := selectsMarked(found[0].Body); !reflect.DeepEqual(marked, want) {
				t.Errorf("%s editable %v: the selects mark %q, want %q", c.name, editable, marked, want)
			}
		}
	}
}

// selectTag is a select of a page: its options; selectedTwice an option
// that writes selected twice.
var (
	selectTag     = regexp.MustCompile(`(?s)<select[^>]*>(.*?)</select>`)
	selectedTwice = regexp.MustCompile(`<option[^>]* selected[^>]* selected[^>]*>`)
)

// TestFormSecretsCoherence renders the FormSecrets case, whose block holds
// a multiple select of a sensitive field and not the form's attributes,
// with the table the page carries: the descriptor only where a render
// noted it (render.Context.UseForm). After a failure the browser keeps the
// author's selected as the server does: it knows the field is sensitive.
func TestFormSecretsCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	for _, body := range []string{"", "Secret=b", "Yes=true"} {
		var o *render.FormOutcome
		if body != "" {
			o = choiceOutcome(t, body, false)
		}
		found := outcomeRegions(t, "FormSecrets", view.FormSecrets(), o)
		if len(found) != 1 {
			t.Fatalf("%d blocks in FormSecrets", len(found))
		}
		found[0].Table = pageForms(t, view.FormSecrets(), o)
		got := runNode(t, found)[0]
		switch {
		case got.Error != "":
			t.Errorf("%q: the block failed in the browser: %s", body, got.Error)
		case normalized(got.HTML) != normalized(found[0].Body):
			t.Errorf("%q:\nserver  %q\nbrowser %q", body, normalized(found[0].Body), normalized(got.HTML))
		}
		if marked := selectsMarked(found[0].Body); !reflect.DeepEqual(marked, []string{`["a"]`}) {
			t.Errorf("%q: the select marks %q, want a", body, marked)
		}
	}
}

// pageForms returns members d and o of the table of a page that renders c
// showing o (nil for none), as the server writes them: d holds the
// descriptors the render noted alone.
func pageForms(t *testing.T, c templ.Component, o *render.FormOutcome) string {
	t.Helper()
	rc := &render.Context{Request: httptest.NewRequest("POST", "http://localhost/", nil)}
	if o != nil {
		rc.Request = rc.Request.WithContext(render.WithFormOutcome(rc.Request.Context(), o))
	}
	rc.KeepTable()
	if err := c.Render(render.With(rc.Request.Context(), rc), io.Discard); err != nil {
		t.Fatal(err)
	}
	table := rc.SignalTable()
	var members map[string]jsontext.Value
	if err := json.Unmarshal([]byte(strings.TrimSuffix(table[max(strings.Index(table, "{"), 0):], "-->")), &members); err != nil {
		t.Fatalf("%v in %q", err, table)
	}
	maps.DeleteFunc(members, func(k string, _ jsontext.Value) bool { return k != "d" && k != "o" })
	d, err := json.Marshal(members)
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

// selectsMarked returns the options each select of body marks selected, in
// order, each select's as %q writes a list: the value attribute, or else
// the text, collapsed as HTML does.
func selectsMarked(body string) []string {
	var selects []string
	for _, s := range selectTag.FindAllStringSubmatch(body, -1) {
		marked := []string{}
		for _, o := range optionTag.FindAllStringSubmatch(s[1], -1) {
			if !strings.Contains(o[1], " selected") {
				continue
			}
			if v := optionValue.FindStringSubmatch(o[1]); v != nil {
				marked = append(marked, v[1])
			} else {
				marked = append(marked, strings.Join(strings.Fields(o[2]), " "))
			}
		}
		selects = append(selects, fmt.Sprintf("%q", marked))
	}
	return selects
}
