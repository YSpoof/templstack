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
			if strings.Count(m[1], " selected") > 1 {
				t.Errorf("an option selected twice: %s", m[0])
			}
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
// "on" as sent, an int's text. The author's selected on an earlier option
// stays: the browser keeps the last selected option.
func TestFormSelectMarksTheTextSent(t *testing.T) {
	for _, c := range []struct {
		body string
		want [][]string
	}{
		{"", [][]string{{"true"}, nil, {"Choose…"}, {"gold"}}},
		{"Yes=false&Count=2&Plan=pro&Tier=gold", [][]string{{"true", "false"}, {"2"}, {"Choose…", "pro"}, {"gold"}}},
		{"Yes=on&Count=1&Plan=free&Tier=gold", [][]string{{"true", "on"}, {"1"}, {"Choose…", "free"}, {"gold"}}},
	} {
		if got := renderChoice(t, c.body); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: selected %q, want %q", c.body, got, c.want)
		}
	}
}

// Requirement "A form's select shows what was sent", the author's initial:
// a field absent from the submission (a disabled placeholder is not sent)
// keeps the author's selected; one sent with the empty text marks the
// enabled option of that value, and the author's selected on a later
// option gives way; one sent with a text no option holds keeps the
// author's selected, never the browser's first enabled option.
func TestFormSelectKeepsTheInitialOfAFieldNotSent(t *testing.T) {
	for _, c := range []struct {
		body string
		want [][]string
	}{
		{"Yes=true&Count=1&Tier=gold", [][]string{{"true"}, {"1"}, {"Choose…"}, {"gold"}}},
		{"Yes=false&Count=2&Plan=&Tier=", [][]string{{"true", "false"}, {"2"}, {"Choose…"}, {""}}},
		{"Plan=gold&Tier=x", [][]string{{"true"}, nil, {"Choose…"}, {"gold"}}},
		{"Plan=Choose%E2%80%A6", [][]string{{"true"}, nil, {"Choose…"}, {"gold"}}},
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
		{"Yes=false&Count=2&Tier=", [][]string{{"true", "false"}, {"2"}, {"Choose…"}, {""}}},
		{"Plan=pro", [][]string{{"true"}, nil, {"Choose…", "pro"}, {"gold"}}},
	} {
		if got := renderChoiceOutcome(t, c.body, true); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: selected %q, want %q", c.body, got, c.want)
		}
	}
}

// Requirement "A form's select shows what was sent", a multiple one:
// before any submission its author's selected stay, several of them; after
// a failed submission, also after ui.Again, exactly the options whose value
// (or text, for one without a value) is among the texts sent are selected,
// none for a field not sent. Another form's failure keeps the author's.
func TestFormMultipleSelectMarksEveryTextSent(t *testing.T) {
	for _, c := range []struct {
		form, body string
		again      bool
		want       [][]string
	}{
		{"", "", false, [][]string{{"a", "c d"}, {"2"}}},
		{"pagetest.choice", "Plan=pro", false, [][]string{{"a", "c d"}, {"2"}}},
		{"pagetest.multi", "Tags=b&Tags=c+d&Tags=e&Nums=1&Nums=3", false, [][]string{{"b", "c d", "e"}, {"1", "3"}}},
		{"pagetest.multi", "Tags=zz&Nums=x", false, [][]string{nil, nil}},
		{"pagetest.multi", "Nums=2", false, [][]string{nil, {"2"}}},
		{"pagetest.multi", "Tags=e&Nums=3&Nums=1", true, [][]string{{"e"}, {"1", "3"}}},
		{"pagetest.multi", "", true, [][]string{nil, nil}},
	} {
		ctx := ui.NewContext(context.Background())
		if c.form != "" {
			fields, _ := render.FormSpec(c.form)
			typ := reflect.TypeFor[Multi]()
			if c.form == "pagetest.choice" {
				typ = reflect.TypeFor[Choice]()
			}
			sent, err := render.DecodeForm(strings.NewReader(c.body), typ, fields)
			if err != nil {
				t.Fatal(err)
			}
			o := &render.FormOutcome{Name: c.form, Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
			if c.again {
				o.Texts, o.Sent = nil, map[string]bool{}
				for path := range sent.Texts {
					o.Sent[path] = true
				}
			}
			ctx = render.WithFormOutcome(ctx, o)
		}
		var b strings.Builder
		if err := MultiForm().Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		var got [][]string
		for _, s := range strings.Split(b.String(), "<select")[1:] {
			var marked []string
			for _, m := range optionTags.FindAllStringSubmatch(s, -1) {
				switch v := optionValue.FindStringSubmatch(m[1]); {
				case strings.Count(m[1], " selected") > 1:
					t.Errorf("an option selected twice: %s", m[0])
				case !strings.Contains(m[1], " selected"):
				case v != nil:
					marked = append(marked, v[1])
				default:
					marked = append(marked, m[2])
				}
			}
			got = append(got, marked)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q again %v: selected %q, want %q in\n%s", c.form, c.body, c.again, got, c.want, b.String())
		}
	}
}

// Requirement "A form's select shows what was sent", a multiple one beside
// single ones: each select marks its own field, a single one after a
// multiple one and a multiple one after a single one alike; the disabled
// option the author selects keeps its selected; written disabled
// (disabled?={ locked } true), the multiple select shows the texts shown
// and keeps its author's selected; after ui.Again the slice the function
// set shows though it was not sent. An option both sent and kept as its
// author's writes selected once.
func TestFormMixedSelects(t *testing.T) {
	for _, c := range []struct {
		body   string
		again  bool
		locked bool
		want   [][]string
	}{
		{"", false, false, [][]string{{"p"}, {"a", "x"}, {"p"}}},
		{"", false, true, [][]string{{"p"}, {"a", "x"}, {"p"}}},
		{"Pick=q&Tags=b", false, false, [][]string{{"p", "q"}, {"b", "x"}, {"p", "q"}}},
		{"Pick=q&Tags=b", false, true, [][]string{{"p", "q"}, {"a", "b", "x"}, {"p", "q"}}},
		{"Tags=a&Tags=x", false, true, [][]string{{"p"}, {"a", "x"}, {"p"}}},
		{"Tags=x", false, false, [][]string{{"p"}, {"x"}, {"p"}}},
		{"Nums=1", false, false, [][]string{{"p"}, {"x"}, {"p"}}},
		{"Nums=1", false, true, [][]string{{"p"}, {"a", "x"}, {"p"}}},
		{"Nums=1", true, false, [][]string{{"p"}, {"b", "x"}, {"p"}}},
		{"Nums=1", true, true, [][]string{{"p"}, {"a", "b", "x"}, {"p"}}},
	} {
		ctx := ui.NewContext(context.Background())
		if c.body != "" {
			fields, _ := render.FormSpec("pagetest.multi")
			sent, err := render.DecodeForm(strings.NewReader(c.body), reflect.TypeFor[Multi](), fields)
			if err != nil {
				t.Fatal(err)
			}
			o := &render.FormOutcome{Name: "pagetest.multi", Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
			if c.again { // the function set Tags, which was not sent
				o.Texts, o.Sent = nil, map[string]bool{"Nums": true}
				o.Input.FieldByName("Tags").Set(reflect.ValueOf([]string{"b"}))
			}
			ctx = render.WithFormOutcome(ctx, o)
		}
		var b strings.Builder
		if err := MixedForm(c.locked).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		if got := marked(t, b.String()); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q again %v locked %v: selected %q, want %q in\n%s", c.body, c.again, c.locked, got, c.want, b.String())
		}
	}
}

// marked returns the values of the options each select of page marks
// selected: the value attribute, or else the text.
func marked(t *testing.T, page string) [][]string {
	t.Helper()
	var got [][]string
	for _, s := range strings.Split(page, "<select")[1:] {
		var values []string
		for _, m := range optionTags.FindAllStringSubmatch(s, -1) {
			switch v := optionValue.FindStringSubmatch(m[1]); {
			case strings.Count(m[1], " selected") > 1:
				t.Errorf("an option selected twice: %s", m[0])
			case !strings.Contains(m[1], " selected"):
			case v != nil:
				values = append(values, v[1])
			default:
				values = append(values, m[2])
			}
		}
		got = append(got, values)
	}
	return got
}

// optionMarked is an option a page marks selected, and checkedRadio a radio
// it checks: the value.
var (
	optionMarked = regexp.MustCompile(`<option value="([a-z]*)"[^>]* selected`)
	checkedRadio = regexp.MustCompile(`<input type="radio" value="([a-z]+)"[^>]* checked`)
	checkboxTag  = regexp.MustCompile(`<input type="checkbox" value="([a-z]+)"[^>]*? name="(\w+)"[^>]*>`)
)

// Requirement "A choice that must be made", on a page without script: a
// *bool sent empty or not at all keeps the placeholder, its value a text
// no option holds too; one sent marks its option and checks its radio;
// after ui.Again a nil field shows nothing, the placeholder stays, and a
// pointer to false marks "false". The radio its author checks, the later
// one, is checked while the field was not sent; once it was, only the
// radio of the text sent is, none for a text no radio holds, so a second
// save sends nothing the visitor did not choose.
func TestMustFormShowsAPointer(t *testing.T) {
	for _, c := range []struct {
		body   string
		again  bool
		marked []string
		radio  []string
	}{
		{"", false, []string{""}, []string{"false"}},
		{"Buy=", false, []string{""}, nil},
		{"Buy=true", false, []string{"", "true"}, []string{"true"}},
		{"Buy=false", false, []string{"", "false"}, []string{"false"}},
		{"Buy=maybe", false, []string{""}, nil},
		{"Buy=", true, []string{""}, []string{"false"}},
		{"Buy=false", true, []string{"", "false"}, []string{"false"}},
		{"Buy=true&Keep=true", true, []string{"", "true"}, []string{"true"}},
	} {
		ctx := ui.NewContext(context.Background())
		if c.body != "" || c.again {
			fields, _ := render.FormSpec("pagetest.must")
			sent, err := render.DecodeForm(strings.NewReader(c.body), reflect.TypeFor[Must](), fields)
			if err != nil {
				t.Fatal(err)
			}
			o := &render.FormOutcome{Name: "pagetest.must", Input: sent.Input, Errors: map[string]string{"": "x"}, Texts: sent.Texts}
			if c.again {
				o.Texts, o.Sent = nil, map[string]bool{"Buy": true}
			}
			ctx = render.WithFormOutcome(ctx, o)
		}
		var b strings.Builder
		if err := MustForm().Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		var marked, radio []string
		for _, m := range optionMarked.FindAllStringSubmatch(b.String(), -1) {
			marked = append(marked, m[1])
		}
		for _, m := range checkedRadio.FindAllStringSubmatch(b.String(), -1) {
			radio = append(radio, m[1])
		}
		if !reflect.DeepEqual(marked, c.marked) || !reflect.DeepEqual(radio, c.radio) {
			t.Errorf("%q again %v: marked %q, checked %q; want %q, %q in\n%s", c.body, c.again, marked, radio, c.marked, c.radio, b.String())
		}
	}
}

// renderMust renders MustForm for the outcome of form, a failed submission
// whose body is body (ui.Again's when again), or for none when form is "";
// it returns the checked boxes, name=value.
func renderMust(t *testing.T, form, body string, again bool) []string {
	t.Helper()
	ctx := ui.NewContext(context.Background())
	if form != "" {
		fields, _ := render.FormSpec(form)
		typ := reflect.TypeFor[Must]()
		if form == "pagetest.plan" {
			typ = reflect.TypeFor[Plan]()
		}
		sent, err := render.DecodeForm(strings.NewReader(body), typ, fields)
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
		ctx = render.WithFormOutcome(ctx, o)
	}
	var b strings.Builder
	if err := MustForm().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	var checked []string
	for _, m := range checkboxTag.FindAllStringSubmatch(b.String(), -1) {
		if strings.Count(m[0], " checked") > 1 {
			t.Errorf("a box checked twice: %s", m[0])
		}
		if strings.Contains(m[0], " checked") {
			checked = append(checked, m[2]+"="+m[1])
		}
	}
	return checked
}

// Requirement "A checkbox shows what was sent": the checked its author
// writes holds while the page shows no outcome of the form (a first render,
// another form's failure); once it shows one a box is checked as sent, and
// one the visitor unchecked, which sent nothing, stays unchecked, also in a
// group over a slice and after ui.Again. A box written disabled keeps its
// author's checked: the visitor could not change it.
func TestMustFormCheckboxes(t *testing.T) {
	for _, c := range []struct {
		form, body string
		again      bool
		want       []string
	}{
		{"", "", false, []string{"Keep=true", "Locked=true", "Picks=a"}},
		{"pagetest.plan", "Plan=pro", false, []string{"Keep=true", "Locked=true", "Picks=a"}},
		{"pagetest.must", "Buy=true", false, []string{"Locked=true"}},
		{"pagetest.must", "Buy=true&Keep=true&Picks=b", false, []string{"Keep=true", "Locked=true", "Picks=b"}},
		{"pagetest.must", "Buy=true&Keep=true", true, []string{"Keep=true", "Locked=true"}},
		{"pagetest.must", "Picks=a&Picks=b", true, []string{"Locked=true", "Picks=a", "Picks=b"}},
	} {
		if got := renderMust(t, c.form, c.body, c.again); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q again %v: checked %q, want %q", c.form, c.body, c.again, got, c.want)
		}
	}
}
