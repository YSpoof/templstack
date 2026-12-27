package pagetest

import (
	"context"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// checkedInputs are the inputs a page marks checked, by the value written.
var checkedInputs = regexp.MustCompile(`<input[^>]* value="([^"]*)"[^>]* checked[ />]`)

// renderOwn renders page for a failed submission of ownForm that sent sent, nil
// for a first render, again as ui.Again leaves it. It returns the page and the
// values of the inputs marked checked.
func renderOwn(t *testing.T, page templ.Component, sent url.Values, again bool) (string, []string) {
	t.Helper()
	ctx := ui.NewContext(context.Background())
	if sent != nil {
		fields, _ := render.FormSpec("pagetest.own")
		decoded, err := render.DecodeForm(strings.NewReader(sent.Encode()), reflect.TypeFor[Own](), fields)
		if err != nil {
			t.Fatal(err)
		}
		o := &render.FormOutcome{Name: "pagetest.own", Input: decoded.Input, Errors: map[string]string{"": "x"}, Texts: decoded.Texts}
		if again {
			o.Texts, o.Sent = nil, map[string]bool{}
			for path := range decoded.Texts {
				o.Sent[path] = true
			}
		}
		ctx = render.WithFormOutcome(ctx, o)
	}
	var b strings.Builder
	if err := page.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range checkedInputs.FindAllStringSubmatch(b.String(), -1) {
		got = append(got, m[1])
	}
	return b.String(), got
}

// Rule: a box or radio whose value is written with character references is
// checked after a failed submission that sent what the browser reads there,
// also after ui.Again, and not for the text as written. An input whose type
// is password once decoded never gives its text back.
func TestOwnValueWithReferences(t *testing.T) {
	for _, c := range []struct {
		name string
		sent url.Values
		want []string
	}{
		{"decoded", url.Values{"Tags": {"R&D", "a&copy=b"}, "Kind": {`"x"`}, "Word": {"hunter2"}}, []string{"R&amp;D", "a&copy=b", "&quot;x&#34;"}},
		{"as written", url.Values{"Tags": {"R&amp;D", "plain"}, "Kind": {"&quot;x&#34;"}}, []string{"plain"}},
	} {
		for _, again := range []bool{false, true} {
			page, got := renderOwn(t, OwnForm(), c.sent, again)
			if !slices.Equal(got, c.want) || strings.Contains(page, "hunter2") {
				t.Errorf("%s, again %v: checked %q, want %q, in\n%s", c.name, again, got, c.want, page)
			}
		}
	}
}

// Rule: the checked an author writes on a box or radio whose type is written
// with character references is its initial value, as on any other: a box the
// visitor unchecked and a radio they left stay so after a failed submission.
func TestOwnInitialsWithReferences(t *testing.T) {
	for _, c := range []struct {
		name string
		sent url.Values
		want []string
	}{
		{"first render", nil, []string{"yes", "b"}},
		{"unchecked, another radio", url.Values{"Kind": {"c"}}, []string{"c"}},
		{"as the author wrote", url.Values{"Agree": {"yes"}, "Kind": {"b"}}, []string{"yes", "b"}},
	} {
		if page, got := renderOwn(t, OwnInitials(), c.sent, false); !slices.Equal(got, c.want) {
			t.Errorf("%s: checked %q, want %q, in\n%s", c.name, got, c.want, page)
		}
	}
}
