package blocks_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// Rule "A row's password field is sensitive in every row": FormRowSecrets
// writes Pin of Teams, which TeamPasswords writes as a password input, as
// a select, a multiple select and a textarea of two rows. After
// a failure and after ui.Again, on the server and in the browser alike,
// they mark nothing and keep their author's, and no text sent for them is
// on the page or in member o; a row's Name shows what was sent.
func TestFormRowSecretsCoherence(t *testing.T) {
	inBrowser := render.FormsInBrowser
	render.FormsInBrowser = func() bool { return true }
	t.Cleanup(func() { render.FormsInBrowser = inBrowser })
	if d := render.DescribeForm("blocks.team"); !slices.Equal(d.Sensitive, []string{"Users.Pin"}) {
		t.Errorf("the descriptor lists %v as sensitive", d.Sensitive)
	}
	const body = "Users.0.Name=n0&Users.0.Pin=a&Users.1.Name=n1&Users.1.Pin=pinsecret1"
	var plan []region
	for _, again := range []bool{false, true} {
		o := teamOutcome(t, body, again)
		member := string(outcomeMember(t, o))
		page, found := formPage(t, "FormRowSecrets", view.FormRowSecrets(), o, "blocks.team")
		if len(found) != 1 {
			t.Fatalf("%d blocks, want 1", len(found))
		}
		if strings.Contains(page, "pinsecret") || strings.Contains(member, "pinsecret") || strings.Contains(member, `"a"`) {
			t.Errorf("again %v: a text sent for a sensitive row field is shown: %s\n%s", again, member, page)
		}
		if marked := selectsMarked(page); !slices.Equal(marked, []string{`["b"]`, `["b"]`}) {
			t.Errorf("again %v: the selects mark %q, want the author's", again, marked)
		}
		if !strings.Contains(page, "author</textarea>") || !strings.Contains(page, `value="n0"`) {
			t.Errorf("again %v: %s", again, page)
		}
		plan = append(plan, found...)
	}
	for i, got := range runNode(t, plan) {
		switch r := plan[i]; {
		case got.Error != "":
			t.Errorf("block %d failed in the browser: %s", i, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("block %d:\nserver  %q\nbrowser %q", i, normalized(r.Body), normalized(got.HTML))
		}
	}
	_ = view.TeamPasswords // registers Pin as a password input
}

// teamOutcome returns the failed submission body of Teams; again, the
// outcome ui.Again leaves: the input decoded, the paths sent, no text.
func teamOutcome(t *testing.T, body string, again bool) *render.FormOutcome {
	t.Helper()
	spec, _ := render.FormSpec("blocks.team")
	sent, err := render.DecodeForm(strings.NewReader(body), reflect.TypeFor[view.Team](), spec)
	if err != nil {
		t.Fatal(err)
	}
	o := &render.FormOutcome{Name: "blocks.team", Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
	if again {
		o.Texts, o.Sent = nil, map[string]bool{}
		for path := range sent.Texts {
			o.Sent[path] = true
		}
	}
	return o
}
