package blocks_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// formSelectCases are the failed submissions the FormSelects case shows:
// body "" for none; again, the outcome ui.Again leaves: the input
// decoded, the paths sent, no text. A body of an Email is the failure of
// another form of the page, Signups (other).
var formSelectCases = []struct {
	body  string
	again bool
}{
	{"", false},
	{"Yes=false&Count=2&Plan=pro&Tier=gold", false},
	{"Yes=on&Count=1&Plan=free&Tier=", false},
	{"Yes=true&Tier=", false},
	{"Yes=true&Plan=gold&Tier=x", false},
	{"Plan=gold&Tier=x", false},
	{"Plan=Choose%E2%80%A6&Late=x", false},
	{"Plan=zz&Late=zz", false},
	{"Late=", false},
	{"Yes=maybe&Count=x", false},
	{"Must=", false},
	{"Must=true", false},
	{"Must=false", false},
	{"Must=maybe", false},
	{"Must=&Plan=pro", true},
	{"Must=false", true},
	{"Tags=b", false},
	{"Tags=a&Tags=b", true},
	{"Tags=b&Tags=c+d&Nums=1&Nums=3", false},
	{"Tags=e&Tags=zz&Nums=2", true},
	{"Tags=zz&Nums=x", false},
	{"Rows.0.Pick=", false},
	{"Rows.0.Pick=true", false},
	{"Rows.0.Pick=false", true},
	{"Rows.0.Pick=", true},
	{"Keep=true&Picks=b", false},
	{"Picks=a", true},
	{"Email=a", false},
	{"Yes=true&Note=%0Afoo", false},
	{"Yes=true&Note=%0D%0Afoo", false},
	{"Yes=true&Note=%0A%0A", false},
	{"Yes=false&Count=2&Tier=", true},
	{"Plan=pro&Note=%0Afoo", true},
}

// TestFormSelectsCoherence renders the FormSelects case on the server for
// each failed submission and its block in the browser with the table that
// page carries, the descriptor and the outcome (member o as the server
// writes it), and compares the markup: the selects mark the same options,
// and the textarea holds the text sent whole.
func TestFormSelectsCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	var plan []region
	for _, c := range formSelectCases {
		plan = append(plan, choiceRegions(t, "FormSelects", view.FormSelects(), c.body, c.again)...)
	}
	results := runNode(t, plan)
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("%v: the block failed in the browser: %s", formSelectCases[i], got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%v:\nserver  %q\nbrowser %q", formSelectCases[i], normalized(r.Body), normalized(got.HTML))
		}
		// A checkbox its author checks: checked while the page shows no
		// outcome of the form, else as sent; a disabled one keeps it.
		c := formSelectCases[i]
		var boxes []string
		for _, m := range checkboxTag.FindAllStringSubmatch(r.Body, -1) {
			if strings.Contains(m[0], " checked") {
				boxes = append(boxes, m[2]+"="+m[1])
			}
		}
		wantBoxes := []string{"Keep=true", "Lock=true", "Picks=a"}
		switch {
		case c.body != "" && !other(c.body) && c.body == "Keep=true&Picks=b":
			wantBoxes = []string{"Keep=true", "Lock=true", "Picks=b"}
		case c.body != "" && !other(c.body) && c.body == "Picks=a":
			wantBoxes = []string{"Lock=true", "Picks=a"}
		case c.body != "" && !other(c.body):
			wantBoxes = []string{"Lock=true"}
		}
		if !reflect.DeepEqual(boxes, wantBoxes) {
			t.Errorf("%v: checked %q, want %q", c, boxes, wantBoxes)
		}
		// A multiple select marks every option sent, none for a field not
		// sent; its author's selected holds while the page shows no outcome
		// of the form.
		wantMany := []string{"Tags=a,c d", "Nums=2"}
		if c.body != "" && !other(c.body) {
			sent, _ := url.ParseQuery(c.body)
			wantMany = nil
			for _, s := range []struct {
				name    string
				options []string
			}{{"Tags", []string{"a", "b", "c d", "e"}}, {"Nums", []string{"1", "2", "3"}}} {
				var marked []string
				for _, o := range s.options {
					if slices.Contains(sent[s.name], o) {
						marked = append(marked, o)
					}
				}
				wantMany = append(wantMany, s.name+"="+strings.Join(marked, ","))
			}
		}
		if got := multipleSelected(r.Body); !reflect.DeepEqual(got, wantMany) {
			t.Errorf("%v: the multiple selects mark %q, want %q", c, got, wantMany)
		}
		// A row's *bool shows the text sent; nil keeps the placeholder.
		rowSel := map[string]string{"Rows.0.Pick=true": `<option value="true" selected>yes`, "Rows.0.Pick=false": `<option value="false" selected>no`}[formSelectCases[i].body]
		if rowSel != "" && !strings.Contains(r.Body, rowSel) {
			t.Errorf("%v: the row's select does not mark %s: %q", formSelectCases[i], rowSel, r.Body)
		}
		// A textarea with content of its own writes one "\n" first, which
		// HTML drops after <textarea>: the content stays whole.
		if !strings.Contains(r.Body, ">\n\nlead</textarea>") || !strings.Contains(r.Body, ">\nplain</textarea>") {
			t.Errorf("%v: a textarea with content of its own writes no line break first: %q", formSelectCases[i], r.Body)
		}
		// A note that starts with a line break keeps it: one "\n" in
		// front, which HTML drops after <textarea>.
		sent, _ := url.ParseQuery(formSelectCases[i].body)
		if note := sent.Get("Note"); strings.HasPrefix(note, "\n") || strings.HasPrefix(note, "\r") {
			if !strings.Contains(r.Body, ">\n"+note+"</textarea>") {
				t.Errorf("%v: the textarea loses the first line break: %q", formSelectCases[i], r.Body)
			}
		}
	}
	if len(plan) != len(formSelectCases) {
		t.Errorf("%d blocks for %d submissions", len(plan), len(formSelectCases))
	}
}

// choiceRegions renders c on the server with the failed submission body
// ("" for none; again, the outcome ui.Again leaves: the input decoded, the
// paths sent, no text) and returns its blocks, each with the table the
// page carries: the descriptor and the outcome, member o as the server
// writes it. A body of an Email is the failure of Signups (other).
func choiceRegions(t *testing.T, name string, c templ.Component, body string, again bool) []region {
	t.Helper()
	if body == "" {
		return outcomeRegions(t, name, c, nil)
	}
	return outcomeRegions(t, name, c, choiceOutcome(t, body, again))
}

// choiceOutcome returns the failed submission body of Choices, or of
// Signups for a body of an Email (other); again, the outcome ui.Again
// leaves: the input decoded, the paths sent, no text.
func choiceOutcome(t *testing.T, body string, again bool) *render.FormOutcome {
	t.Helper()
	form, typ := "blocks.choice", reflect.TypeFor[view.Choice]()
	if other(body) {
		form, typ = "blocks.signup", reflect.TypeFor[view.Signup]()
	}
	spec, _ := render.FormSpec(form)
	sent, err := render.DecodeForm(strings.NewReader(body), typ, spec)
	if err != nil {
		t.Fatal(err)
	}
	o := &render.FormOutcome{Name: form, Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
	if again {
		o.Texts, o.Sent = nil, map[string]bool{}
		for path := range sent.Texts {
			o.Sent[path] = true
		}
	}
	return o
}

// outcomeRegions renders c on the server showing the outcome o, nil for
// none, and returns its blocks as choiceRegions does.
func outcomeRegions(t *testing.T, name string, c templ.Component, o *render.FormOutcome) []region {
	t.Helper()
	_, found := outcomePage(t, name, c, o)
	return found
}

// outcomePage is outcomeRegions with the page the server wrote too.
func outcomePage(t *testing.T, name string, c templ.Component, o *render.FormOutcome) (string, []region) {
	t.Helper()
	return formPage(t, name, c, o, "blocks.choice")
}

// formPage is outcomePage for a page whose table describes the form form.
func formPage(t *testing.T, name string, c templ.Component, o *render.FormOutcome, form string) (string, []region) {
	t.Helper()
	rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost/", nil)}
	ctx := render.With(context.Background(), rc)
	table := map[string]any{"d": []any{render.DescribeForm(form).Wire()}}
	if o != nil {
		ctx = render.WithFormOutcome(ctx, o)
		table["o"] = outcomeMember(t, o)
	}
	d, err := json.Marshal(table, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	found := regions(t, name, b.String(), rc.Token())
	for i := range found {
		found[i].Table, found[i].Location = string(d), "/"
	}
	return b.String(), found
}

// TestFormLocksCoherence renders the FormLocks case, editable and not, on
// the server and in the browser with no outcome, Keep sent, and Keep
// absent: the markup is the same, and the box is checked unless the page
// shows a submission without Keep and the box is enabled.
func TestFormLocksCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	type lockCase struct {
		editable bool
		body     string
	}
	var plan []region
	var cases []lockCase
	for _, editable := range []bool{true, false} {
		for _, body := range []string{"", "Keep=true", "Yes=true"} {
			found := choiceRegions(t, "FormLocks", view.FormLocks(view.Settings{Editable: editable}), body, false)
			if len(found) != 1 {
				t.Fatalf("%d blocks in FormLocks", len(found))
			}
			plan, cases = append(plan, found...), append(cases, lockCase{editable, body})
		}
	}
	results := runNode(t, plan)
	for i, r := range plan {
		c := cases[i]
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("%v: the block failed in the browser: %s", c, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%v:\nserver  %q\nbrowser %q", c, normalized(r.Body), normalized(got.HTML))
		}
		if got, want := strings.Contains(r.Body, " disabled"), !c.editable; got != want {
			t.Errorf("%v: disabled %v, want %v: %q", c, got, want, r.Body)
		}
		if got, want := strings.Contains(r.Body, " checked"), c.body != "Yes=true" || !c.editable; got != want {
			t.Errorf("%v: checked %v, want %v: %q", c, got, want, r.Body)
		}
	}
}

// multipleSelect is a multiple select of a page: its name and options;
// optionTag an option: its attributes and text; optionValue its value.
var (
	multipleSelect = regexp.MustCompile(`(?s)<select multiple[^>]*? name="(\w+)"[^>]*>(.*?)</select>`)
	optionTag      = regexp.MustCompile(`<option([^>]*)>([^<]*)`)
	optionValue    = regexp.MustCompile(` value="([^"]*)"`)
)

// multipleSelected returns the options each multiple select of body marks
// selected, in order, as NAME=V1,V2: the value attribute, or else the
// text.
func multipleSelected(body string) []string {
	var selects []string
	for _, s := range multipleSelect.FindAllStringSubmatch(body, -1) {
		var marked []string
		for _, o := range optionTag.FindAllStringSubmatch(s[2], -1) {
			if !strings.Contains(o[1], " selected") {
				continue
			}
			if v := optionValue.FindStringSubmatch(o[1]); v != nil {
				marked = append(marked, v[1])
			} else {
				marked = append(marked, o[2])
			}
		}
		selects = append(selects, s[1]+"="+strings.Join(marked, ","))
	}
	return selects
}

// other reports a body of Signups, another form of the page.
func other(body string) bool { return strings.HasPrefix(body, "Email=") }

// checkboxTag is a checkbox of a page: its value and its name.
var checkboxTag = regexp.MustCompile(`<input type="checkbox" value="([a-z]+)"[^>]*? name="(\w+)"[^>]*>`)

// outcomeMember returns member o of the table of a page that shows the
// failed submission o, as the server writes it.
func outcomeMember(t *testing.T, o *render.FormOutcome) jsontext.Value {
	t.Helper()
	rc := &render.Context{Request: httptest.NewRequest("POST", "http://localhost/", nil)}
	rc.Request = rc.Request.WithContext(render.WithFormOutcome(rc.Request.Context(), o))
	rc.KeepTable()
	table := rc.SignalTable()
	start := strings.Index(table, "{")
	var members map[string]jsontext.Value
	if err := json.Unmarshal([]byte(strings.TrimSuffix(table[max(start, 0):], "-->")), &members); err != nil {
		t.Fatalf("%v in %q", err, table)
	}
	return members["o"]
}
