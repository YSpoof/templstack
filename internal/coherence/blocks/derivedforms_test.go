package blocks_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// TestDerivedFormsCoherence renders values derived from a form and from an
// instance of it on the server, on a fresh page and showing the failed
// submission of either, and their block in the browser from the captures
// the block's payload carries, and compares the markup.
func TestDerivedFormsCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	failed := func(key string) *render.FormOutcome {
		return &render.FormOutcome{Name: "blocks.choice", Key: key, Input: reflect.ValueOf(view.Choice{Count: 41}), Errors: map[string]string{"Plan": `is "gone" & <b>`}}
	}
	cases := []struct {
		name    string
		outcome *render.FormOutcome
		want    []string
	}{
		{"fresh", nil, []string{`title="/"`, "P-->6<"}},
		{"the form failed", failed(""), []string{`&#34; &amp; &lt;b&gt;/"`, "P-->42<", "P-->6<", "<b>refused</b>"}},
		{"the instance failed", failed("k"), []string{`title="/is `, "P-->6<", "P-->42<"}},
	}
	var plan []region
	for _, c := range cases {
		found := outcomeRegions(t, "DerivedForms", view.DerivedForms(), c.outcome)
		if len(found) != 1 {
			t.Fatalf("%s: %d blocks", c.name, len(found))
		}
		plan = append(plan, found...)
	}
	results := runNode(t, plan)
	for i, r := range plan {
		c, got := cases[i], results[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: the block failed in the browser: %s", c.name, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%s:\nserver  %q\nbrowser %q", c.name, normalized(r.Body), normalized(got.HTML))
		}
		for _, want := range c.want {
			if !strings.Contains(normalized(r.Body), want) {
				t.Errorf("%s: no %q in %q", c.name, want, normalized(r.Body))
			}
		}
	}
}
