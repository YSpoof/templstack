package blocks_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

var (
	// inputTag is an input of FormChecked: its type, its attributes.
	inputTag = regexp.MustCompile(`<input type="(checkbox|radio)"([^>]*)>`)
	nameAttr = regexp.MustCompile(` name="(\w+)"`)
	// valueAttr is the value attribute of a checkbox or radio.
	valueAttr = regexp.MustCompile(` value="(\w+)"`)
)

// checkedBy returns the controls html writes checked, as name=value.
func checkedBy(html string) []string {
	var out []string
	for _, m := range inputTag.FindAllStringSubmatch(html, -1) {
		if !strings.Contains(m[2], " checked") {
			continue
		}
		out = append(out, nameAttr.FindStringSubmatch(m[2])[1]+"="+valueAttr.FindStringSubmatch(m[2])[1])
	}
	return out
}

// TestFormCheckedCoherence renders FormChecked, with the author's checked
// on and off, on the server and in the browser with no outcome, with
// failures that sent the fields, that sent others, and another form's:
// the markup is the same; a box is checked as the author wrote it until
// the page shows an outcome of the form, then as sent; a radio is checked
// as the author wrote it until a text was sent for its field, then only the
// one that holds the text.
func TestFormCheckedCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	type checkedCase struct {
		on   bool
		body string
		want []string
	}
	var plan []region
	var cases []checkedCase
	for _, on := range []bool{true, false} {
		initial, radio := []string{"Plan=pro"}, "Plan=pro"
		if on {
			initial, radio = []string{"Keep=true", "Lock=true", "Plan=free"}, "Plan=free"
		}
		for _, c := range []checkedCase{
			{body: "", want: initial},
			{body: "Email=a", want: initial},
			{body: "Keep=true&Lock=true&Plan=pro", want: []string{"Keep=true", "Lock=true", "Plan=pro"}},
			{body: "Plan=free", want: []string{"Plan=free"}},
			{body: "Keep=true&Plan=gold", want: []string{"Keep=true"}},
			{body: "Yes=true", want: []string{radio}},
		} {
			found := choiceRegions(t, "FormChecked", view.FormChecked(on), c.body, false)
			if len(found) != 1 {
				t.Fatalf("%d blocks in FormChecked", len(found))
			}
			c.on = on
			plan, cases = append(plan, found...), append(cases, c)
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
		if got := checkedBy(r.Body); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: checked %q, want %q in %s", c, got, c.want, r.Body)
		}
	}
}
