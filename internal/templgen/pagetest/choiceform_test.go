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

// optionTags are the options of a page: attributes, text.
var optionTags = regexp.MustCompile(`<option([^>]*)>([^<]*)`)

// optionValue is an option's value attribute.
var optionValue = regexp.MustCompile(` value="([^"]*)"`)

// renderChoice renders ChoiceForm for a failed submission of choiceForm
// whose body is body, with an error on no select's field; body "" renders
// the first render. It returns the values of the options marked selected
// in each select: the value attribute, or else the text.
func renderChoice(t *testing.T, body string) [][]string {
	t.Helper()
	return renderChoiceOutcome(t, body, false)
}

// renderChoiceOutcome is renderChoice, with again the outcome as ui.Again
// leaves it: the input decoded, the paths sent, no text.
func renderChoiceOutcome(t *testing.T, body string, again bool) [][]string {
	t.Helper()
	ctx := ui.NewContext(context.Background())
	if body != "" {
		fields, _ := render.FormSpec("pagetest.choice")
		sent, err := render.DecodeForm(strings.NewReader(body), reflect.TypeFor[Choice](), fields)
		if err != nil {
			t.Fatal(err)
		}
		o := &render.FormOutcome{Name: "pagetest.choice", Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
		if again {
			o.Texts, o.Sent = nil, map[string]bool{}
			for path := range sent.Texts {
				o.Sent[path] = true
			}
		}
		ctx = render.WithFormOutcome(ctx, o)
	}
	var b strings.Builder
	if err := ChoiceForm().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	var got [][]string
	for _, s := range strings.Split(b.String(), "<select")[1:] {
		var marked []string
		for _, m := range optionTags.FindAllStringSubmatch(s, -1) {
			if !strings.Contains(m[1], " selected") {
				continue
			}
			if v := optionValue.FindStringSubmatch(m[1]); v != nil {
				marked = append(marked, v[1])
			} else {
				marked = append(marked, m[2])
			}
		}
		got = append(got, marked)
	}
	return got
}

// Requirement "A form's select shows what was sent", on a page without
// script: after a failed submission the option that holds the text sent
// for the field is marked, whatever the field's type: a bool's "false" and
// "on" as sent, an int's text.
func TestFormSelectMarksTheTextSent(t *testing.T) {
	for _, c := range []struct {
		body string
		want [][]string
	}{
		{"", [][]string{{"true"}, nil, {"Choose…"}, {"gold"}}},
		{"Yes=false&Count=2&Plan=pro&Tier=gold", [][]string{{"false"}, {"2"}, {"pro"}, {"gold"}}},
		{"Yes=on&Count=1&Plan=free&Tier=gold", [][]string{{"on"}, {"1"}, {"free"}, {"gold"}}},
	} {
		if got := renderChoice(t, c.body); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: selected %q, want %q", c.body, got, c.want)
		}
	}
}

// Requirement "A form's select shows what was sent", the author's initial:
// a field absent from the submission (a disabled placeholder is not sent)
// keeps the author's selected; one sent with the empty text marks the
// enabled option of that value; one sent with a text no option holds marks
// none, the author's off too, where the browser shows the first enabled
// option.
func TestFormSelectKeepsTheInitialOfAFieldNotSent(t *testing.T) {
	for _, c := range []struct {
		body string
		want [][]string
	}{
		{"Yes=true&Count=1&Tier=gold", [][]string{{"true"}, {"1"}, {"Choose…"}, {"gold"}}},
		{"Yes=false&Count=2&Plan=&Tier=", [][]string{{"false"}, {"2"}, nil, {""}}},
		{"Plan=gold&Tier=x", [][]string{{"true"}, nil, nil, nil}},
	} {
		if got := renderChoice(t, c.body); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: selected %q, want %q", c.body, got, c.want)
		}
	}
}

// Requirement "A form's select shows what was sent", after ui.Again: a
// field sent shows its value, the zero value too (a bool's "false"); a
// field not sent keeps the author's selected.
func TestFormSelectAfterAgain(t *testing.T) {
	for _, c := range []struct {
		body string
		want [][]string
	}{
		{"Yes=false&Count=2&Tier=", [][]string{{"false"}, {"2"}, {"Choose…"}, {""}}},
		{"Plan=pro", [][]string{{"true"}, nil, {"pro"}, {"gold"}}},
	} {
		if got := renderChoiceOutcome(t, c.body, true); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: selected %q, want %q", c.body, got, c.want)
		}
	}
}
