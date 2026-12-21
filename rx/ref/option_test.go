package ref_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// attrsText writes attrs as the generated code writes a spread.
func attrsText(t *testing.T, ctx context.Context, element string, attrs templ.Attributer) string {
	t.Helper()
	var b strings.Builder
	if err := templruntime.RenderAttributes(ctx, &b, &b, element, attrs); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// options writes the options of values in the select that ctx has open,
// each with OptionValueRef.
func options[T ~string | ~int](t *testing.T, ctx context.Context, values ...T) []string {
	t.Helper()
	var out []string
	for _, v := range values {
		out = append(out, attrsText(t, ctx, "option", ref.OptionValueRef(ctx, v)))
	}
	return out
}

// Requirement "A bound select shows its value": the first option whose
// value equals the bound value is selected, a duplicate after it is not,
// and a value that no option has marks none.
func TestOptionValueRefMarksTheFirstMatch(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		name, value string
		want        []string
	}{
		{"a match", "b", []string{` value="a"`, ` value="b" selected`, ` value="c"`, ` value="b"`}},
		{"no match", "z", []string{` value="a"`, ` value="b"`, ` value="c"`, ` value="b"`}},
		{"the first option", "a", []string{` value="a" selected`, ` value="b"`, ` value="c"`, ` value="b"`}},
	} {
		attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, c.value)))
		ref.OpenSelectRef(ctx)
		got := options(t, ctx, "a", "b", "c", "b")
		ref.CloseSelectRef(ctx)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s: %q\nwant %q", c.name, got, c.want)
		}
	}
}

// An option outside a bound select, or after it closed, writes its value
// alone; an int value compares by its text form.
func TestOptionValueRefOutsideABoundSelect(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	if got := options(t, ctx, "a"); got[0] != ` value="a"` {
		t.Errorf("no select: %q", got)
	}
	attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, "2")))
	ref.OpenSelectRef(ctx)
	if got := options(t, ctx, 1, 2); strings.Join(got, "|") != ` value="1"| value="2" selected` {
		t.Errorf("int values: %q", got)
	}
	ref.CloseSelectRef(ctx)
	if got := options(t, ctx, "2"); got[0] != ` value="2"` {
		t.Errorf("after the select: %q", got)
	}
}

// An option without a value attribute takes its text, stripped and
// collapsed: OptionTextRef writes selected alone, on the first match.
func TestOptionTextRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, "sky blue")))
	ref.OpenSelectRef(ctx)
	var got []string
	for _, text := range []string{"red", " sky\n\t blue ", "sky blue"} {
		got = append(got, attrsText(t, ctx, "option", ref.OptionTextRef(ctx, text)))
	}
	ref.CloseSelectRef(ctx)
	if strings.Join(got, "|") != "| selected|" {
		t.Errorf("%q", got)
	}
}

// An option with a constant value attribute compares it as written: HTML
// strips no space from a value attribute. OptionSelectedRef writes
// selected alone, on the first exact match.
func TestOptionSelectedRefIsExact(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		bound string
		want  string
	}{
		{"", "| selected||"},
		{"a", "|||"},
		{" a ", "||| selected"},
		{"a  b", "|||"},
	} {
		attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, c.bound)))
		ref.OpenSelectRef(ctx)
		var got []string
		for _, v := range []string{" ", "", "a b", " a "} {
			got = append(got, attrsText(t, ctx, "option", ref.OptionSelectedRef(ctx, v)))
		}
		ref.CloseSelectRef(ctx)
		if strings.Join(got, "|") != c.want {
			t.Errorf("bound %q: %q, want %q", c.bound, got, c.want)
		}
	}
}

// BoundTextRef is the text of the value the last binding of a select or
// textarea holds, for a textarea that writes no content of its own; a
// field of a struct and a row's field alike.
func TestBoundTextRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	attrsText(t, ctx, "textarea", ref.BindContentRef(ctx, rx.State(ctx, "a < b")))
	if got := ref.BoundTextRef(ctx); got != "a < b" {
		t.Errorf("Bind: %q", got)
	}
	attrsText(t, ctx, "textarea", ref.BindFieldContentRef(ctx, rx.State(ctx, car{Model: "T"}), "Model"))
	if got := ref.BoundTextRef(ctx); got != "T" {
		t.Errorf("BindField: %q", got)
	}
	attrsText(t, ctx, "textarea", ref.BindAtContentRef(ctx, rx.State(ctx, []kindRow{{Key: 1, Kind: "film"}}), 1, "Kind"))
	if got := ref.BoundTextRef(ctx); got != "film" {
		t.Errorf("BindAt: %q", got)
	}
}

// A textarea's content that starts with a line break gets one "\n" in
// front, which HTML drops after <textarea>: the value shows, and is sent
// again, whole.
func TestBoundTextRefKeepsTheFirstLineBreak(t *testing.T) {
	for v, want := range map[string]string{"\nfoo": "\n\nfoo", "\r\nfoo": "\n\r\nfoo", "\n\n": "\n\n\n", "\rx": "\n\rx", "a\n": "a\n", "": ""} {
		ctx := ui.NewContext(context.Background())
		attrsText(t, ctx, "textarea", ref.BindContentRef(ctx, rx.State(ctx, v)))
		if got := ref.BoundTextRef(ctx); got != want {
			t.Errorf("%q: %q, want %q", v, got, want)
		}
	}
}

// kindRow is a keyed row with a string field, for BindAt on a select.
type kindRow struct {
	Key  int
	Kind string
}

// Requirement "A bound select shows its value", for a form's Field: after
// a failed submission a select marks the option sent and a textarea shows
// the text sent, so a page without script shows what the visitor chose;
// without one the select marks none and the textarea stays empty.
func TestFormFieldSelectAndTextarea(t *testing.T) {
	in := refFieldInput{Plan: "pro", Name: "a < b"}
	for _, c := range []struct {
		name    string
		ctx     context.Context
		options []string
		text    string
	}{
		{"a failed submission", failedField(t, "", in, map[string]string{"Plan": "x"}), []string{"", " selected"}, "a < b"},
		{"no submission", renderCtx("/signup"), []string{"", ""}, ""},
	} {
		ref.FormField(c.ctx, refField, "Plan", "select", "")
		ref.OpenSelectRef(c.ctx)
		var got []string
		for _, v := range []string{"free", "pro"} {
			got = append(got, attrsText(t, c.ctx, "option", ref.OptionTextRef(c.ctx, v)))
		}
		ref.CloseSelectRef(c.ctx)
		ref.FormField(c.ctx, refField, "Name", "textarea", "")
		if strings.Join(got, "|") != strings.Join(c.options, "|") || ref.BoundTextRef(c.ctx) != c.text {
			t.Errorf("%s: options %q, textarea %q", c.name, got, ref.BoundTextRef(c.ctx))
		}
	}
}

// An option of a block inside a bound select is not marked: the browser
// renders the block again alone, where no select is open. A select inside
// a block marks its options.
func TestOptionValueRefInABlock(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	rc := render.From(ctx)
	attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, "a")))
	ref.OpenSelectRef(ctx)
	rc.OpenBlock(false)
	if got := options(t, ctx, "a"); got[0] != ` value="a"` {
		t.Errorf("a block inside the select: %q", got)
	}
	attrsText(t, ctx, "select", ref.BindContentRef(ctx, rx.State(ctx, "a")))
	ref.OpenSelectRef(ctx)
	if got := options(t, ctx, "a"); got[0] != ` value="a" selected` {
		t.Errorf("a select inside the block: %q", got)
	}
	ref.CloseSelectRef(ctx)
	rc.CloseBlock()
}

// Requirement "A form's select shows what was sent": the selected an
// author writes on an option of a select with a form's Field, its initial
// value, written after the option's own mark, holds unless an earlier
// option holds the text sent: a later option that holds it is selected
// too, the last one, which the browser keeps; a text no option holds keeps
// the author's.
func TestOptionInitialRef(t *testing.T) {
	for _, c := range []struct {
		name string
		ctx  context.Context
		want string
	}{
		{"first render", renderCtx("/signup"), "| selected|"},
		{"an earlier option sent", failedField(t, "", refFieldInput{Plan: "pro"}, map[string]string{"Plan": "x"}), " selected||"},
		{"the initial option sent", failedField(t, "", refFieldInput{Plan: "free"}, map[string]string{"Plan": "x"}), "| selected|"},
		{"a later option sent", failedField(t, "", refFieldInput{Plan: "team"}, map[string]string{"Plan": "x"}), "| selected| selected"},
		{"a text no option holds", failedField(t, "", refFieldInput{Plan: "gold"}, map[string]string{"Plan": "x"}), "| selected|"},
	} {
		ref.FormField(c.ctx, refField, "Plan", "select", "")
		ref.OpenSelectRef(c.ctx)
		var got []string
		for _, o := range []struct {
			value   string
			initial bool
		}{{"pro", false}, {"free", true}, {"team", false}} {
			text := attrsText(t, c.ctx, "option", ref.OptionSelectedRef(c.ctx, o.value)) + attrsText(t, c.ctx, "option", ref.OptionInitialRef(c.ctx, o.initial))
			got = append(got, text)
		}
		ref.CloseSelectRef(c.ctx)
		if strings.Join(got, "|") != c.want {
			t.Errorf("%s: %q, want %q", c.name, strings.Join(got, "|"), c.want)
		}
	}
}

// Requirement "A radio group shows what was sent": the checked an author
// writes on a radio with a form's Field, written after Field's own
// attributes, holds while the render knows no text sent for the field;
// once it knows one, only the radio of that text is checked, and none for a
// text no radio holds.
func TestCheckedInitialRef(t *testing.T) {
	for _, c := range []struct {
		name string
		ctx  context.Context
		want string
	}{
		{"first render", renderCtx("/signup"), "| checked"},
		{"not sent", failedField(t, "", refFieldInput{Name: "x"}, map[string]string{"Name": "x"}), "| checked"},
		{"another radio sent", failedField(t, "", refFieldInput{Plan: "pro"}, map[string]string{"Plan": "x"}), " checked|"},
		{"the author's radio sent", failedField(t, "", refFieldInput{Plan: "team"}, map[string]string{"Plan": "x"}), "| checked"},
		{"a text no radio holds", failedField(t, "", refFieldInput{Plan: "gold"}, map[string]string{"Plan": "x"}), "|"},
	} {
		var got []string
		for _, r := range []struct {
			value   string
			initial bool
		}{{"pro", false}, {"team", true}} {
			attrs := ref.FormField(c.ctx, refField, "Plan", "checked", r.value).Items()
			text := ""
			for _, a := range attrs {
				if a.Key == "checked" {
					text = " checked"
				}
			}
			got = append(got, text+attrsText(t, c.ctx, "input", ref.CheckedInitialRef(c.ctx, r.initial)))
		}
		if strings.Join(got, "|") != c.want {
			t.Errorf("%s: %q, want %q", c.name, strings.Join(got, "|"), c.want)
		}
	}
}

// Requirement "A checkbox shows what was sent": the checked an author
// writes on a checkbox with a form's Field, written after Field's own
// attributes, holds while the page shows no
// outcome of the form instance (a first render, another form's failure);
// once it shows one, Field alone checks the box, as sent: an unchecked box
// sent nothing and stays unchecked. A box written disabled sends nothing
// the visitor chose: it keeps its author's checked.
func TestCheckboxInitialRef(t *testing.T) {
	other := render.WithFormOutcome(renderCtx("/signup"), &render.FormOutcome{Name: "refForm.other", Input: reflect.ValueOf(refFieldInput{}), Errors: map[string]string{"": "x"}})
	for _, c := range []struct {
		name     string
		ctx      context.Context
		disabled bool
		want     string
	}{
		{"first render", renderCtx("/signup"), false, " checked"},
		{"another form's failure", other, false, " checked"},
		{"sent unchecked", failedField(t, "", refFieldInput{Name: "x"}, map[string]string{"Name": "x"}), false, ""},
		{"sent checked", failedField(t, "", refFieldInput{Terms: true}, map[string]string{"Name": "x"}), false, " checked"},
		{"disabled, first render", renderCtx("/signup"), true, " checked"},
		{"disabled after a failure", failedField(t, "", refFieldInput{Name: "x"}, map[string]string{"Name": "x"}), true, " checked"},
	} {
		text := ""
		for _, a := range ref.FormField(c.ctx, refField, "Terms", "checked", "true").Items() {
			if a.Key == "checked" {
				text = " checked"
			}
		}
		text += attrsText(t, c.ctx, "input", ref.CheckboxInitialRef(c.ctx, true, c.disabled))
		if text != c.want {
			t.Errorf("%s: %q, want %q", c.name, text, c.want)
		}
		if off := attrsText(t, c.ctx, "input", ref.CheckboxInitialRef(c.ctx, false, false)); off != "" {
			t.Errorf("%s, not the author's: %q", c.name, off)
		}
	}
}
