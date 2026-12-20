package blocks_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// formSelectCases are the failed submissions the FormSelects case shows:
// body "" for none; again, the outcome ui.Again leaves: the input
// decoded, the paths sent, no text.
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
	fields, _ := render.FormSpec("blocks.choice")
	var plan []region
	for _, c := range formSelectCases {
		rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost/", nil)}
		ctx := render.With(context.Background(), rc)
		table := map[string]any{"d": []any{render.DescribeForm("blocks.choice").Wire()}}
		if c.body != "" {
			sent, err := render.DecodeForm(strings.NewReader(c.body), reflect.TypeFor[view.Choice](), fields)
			if err != nil {
				t.Fatal(err)
			}
			o := &render.FormOutcome{Name: "blocks.choice", Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
			if c.again {
				o.Texts, o.Sent = nil, map[string]bool{}
				for path := range sent.Texts {
					o.Sent[path] = true
				}
			}
			ctx = render.WithFormOutcome(ctx, o)
			table["o"] = outcomeMember(t, o)
		}
		d, err := json.Marshal(table, json.FormatNilSliceAsNull(true))
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := view.FormSelects().Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		for _, r := range regions(t, "FormSelects", b.String(), rc.Token()) {
			r.Table, r.Location = string(d), "/"
			plan = append(plan, r)
		}
	}
	results := runNode(t, plan)
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("%v: the block failed in the browser: %s", formSelectCases[i], got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%v:\nserver  %q\nbrowser %q", formSelectCases[i], normalized(r.Body), normalized(got.HTML))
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
