package pagetest

import (
	"context"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// selectedOptions are the options a page marks selected.
var selectedOptions = regexp.MustCompile(`<option value="([a-z]+)" selected>`)

// Requirement "A form's select shows what was sent", on a page without
// script: the first render shows the author's initial option; after a
// failed submission the option sent, which gives the author's initial on
// a later option way, and the author's initial for a text no option holds;
// the textarea shows the text sent.
func TestFormSelectShowsWhatWasSent(t *testing.T) {
	for _, c := range []struct {
		name     string
		sent     *Plan
		selected []string
		note     string
	}{
		{"first render", nil, []string{"team"}, ""},
		{"another option sent", &Plan{Plan: "pro", Note: "a < b"}, []string{"pro"}, "a &lt; b"},
		{"a text no option holds", &Plan{Plan: "gold"}, []string{"team"}, ""},
	} {
		ctx := ui.NewContext(context.Background())
		if c.sent != nil {
			ctx = render.WithFormOutcome(ctx, &render.FormOutcome{Name: "pagetest.plan", Input: reflect.ValueOf(*c.sent), Errors: map[string]string{"Plan": "x"}})
		}
		var b strings.Builder
		if err := PlanForm("team").Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range selectedOptions.FindAllStringSubmatch(b.String(), -1) {
			got = append(got, m[1])
		}
		if !reflect.DeepEqual(got, c.selected) || !strings.Contains(b.String(), ">"+c.note+"</textarea>") {
			t.Errorf("%s: selected %q in\n%s", c.name, got, b.String())
		}
	}
}
