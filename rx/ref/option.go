package ref

import (
	"context"
	"reflect"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// OptionValueRef is the generated form of OptionValue, and what the
// generator writes for value={ v } on an option of a bound select: value
// with v's text form, then selected when the bound select open in the
// render of ctx holds v and no option before had it, or, a multiple one,
// holds v among its values. Outside a bound select
// it writes the value alone.
func OptionValueRef[T ~string | ~int](ctx context.Context, v T) templ.Attributer {
	text := render.FormatValue(reflect.ValueOf(v))
	attrs := templ.OrderedAttributes{{Key: "value", Value: text}}
	if chosen(ctx, text) {
		attrs = append(attrs, templ.KeyValue[string, any]{Key: "selected", Value: true})
	}
	return attrs
}

// OptionSelectedRef is what the generator writes on an option of a bound
// select after its constant value attribute v, compared as written: it
// writes selected alone, by OptionValueRef's rule.
func OptionSelectedRef(ctx context.Context, v string) templ.Attributer {
	return selected(chosen(ctx, v))
}

// OptionTextRef is what the generator writes on an option of a bound select
// without a value attribute, whose value is its text v, stripped and
// collapsed as HTML does: selected alone, by OptionValueRef's rule.
func OptionTextRef[T ~string | ~int](ctx context.Context, v T) templ.Attributer {
	return selected(chosen(ctx, strings.Join(strings.FieldsFunc(render.FormatValue(reflect.ValueOf(v)), isHTMLSpace), " ")))
}

// OptionInitialRef is what the generator writes for selected written by the
// author on an option of a select with a form's Field, on its condition on,
// after the option's own mark: the form's initial value, or a placeholder,
// selected unless an earlier option holds the value a failed submission
// sent for the select's field. A later option that holds it is selected
// too: the browser shows the last selected option of a select, so a value
// no option holds (a record deleted meanwhile, a forged one) leaves the
// author's option shown.
func OptionInitialRef[T ~bool](ctx context.Context, on T) templ.Attributer {
	rc := render.From(ctx)
	return selected(bool(on) && (rc == nil || !rc.Matched()))
}

// MultipleInitialRef is what the generator writes for selected written by
// the author on an option of a multiple select with a form's Field, on its
// condition on, after the option's own mark, disabled the condition of the
// option's own disabled: selected while the page gives back no texts of the
// select's field (no outcome of the form, a sensitive field), while the
// option or the select is disabled, which sends nothing the visitor chose
// (OpenMultipleRef), and inside a block of the select, whose options are
// not marked. Else the texts given decide alone. An option its mark
// selected already writes it once.
func MultipleInitialRef[T, D ~bool](ctx context.Context, on T, disabled D) templ.Attributer {
	rc := render.From(ctx)
	if rc == nil {
		return selected(bool(on))
	}
	return selected(bool(on) && !rc.Chosen() && (bool(disabled) || !rc.Matched()))
}

// CheckedInitialRef is what the generator writes for checked written by
// the author on a radio with a form's Field, on its condition on, after
// Field's attributes: the initial value of the radio group, checked while
// the render knows no text sent for the field (render.Context.Sent, which
// that Field recorded). Once one was sent, Field checks the radio that
// holds it alone, and none for a text no radio holds: a second submission
// sends nothing the visitor did not choose.
func CheckedInitialRef[T ~bool](ctx context.Context, on T) templ.Attributer {
	rc := render.From(ctx)
	if bool(on) && (rc == nil || !rc.Sent()) {
		return templ.OrderedAttributes{{Key: "checked", Value: true}}
	}
	return templ.OrderedAttributes{}
}

// CheckboxInitialRef is what the generator writes for checked written by
// the author on a checkbox with a form's Field, on its condition on, after
// Field's attributes, disabled the condition of the box's own disabled:
// checked while the page shows no outcome of the form instance (a first
// render, another form's failure: render.Context.ShowsOutcome, which that
// Field recorded). Once it shows one, Field alone checks the box as sent:
// one the visitor unchecked sent nothing and stays unchecked, so a second
// submission does not send it. A box written disabled sends nothing the
// visitor chose: it keeps its author's checked.
func CheckboxInitialRef[T, D ~bool](ctx context.Context, on T, disabled D) templ.Attributer {
	rc := render.From(ctx)
	if bool(on) && (bool(disabled) || rc == nil || !rc.ShowsOutcome()) {
		return templ.OrderedAttributes{{Key: "checked", Value: true}}
	}
	return templ.OrderedAttributes{}
}

// selected returns the attribute selected when on, else none.
func selected(on bool) templ.Attributer {
	if on {
		return templ.OrderedAttributes{{Key: "selected", Value: true}}
	}
	return templ.OrderedAttributes{}
}

// isHTMLSpace reports ASCII white space as HTML defines it.
func isHTMLSpace(r rune) bool { return strings.ContainsRune("\t\n\f\r ", r) }

// chosen reports whether the option of value text is the one the open bound
// select of the render of ctx marks.
func chosen(ctx context.Context, text string) bool {
	rc := render.From(ctx)
	return rc != nil && rc.Choose(text)
}

// OpenSelectRef is what the generator writes first among the options of a
// bound select: the select whose binding the render recorded last is open.
func OpenSelectRef(ctx context.Context) {
	if rc := render.From(ctx); rc != nil {
		rc.OpenSelect()
	}
}

// OpenMultipleRef is what the generator writes first among the options of
// a multiple select with a form's Field and no binding: while the page
// gives back the texts of the field (an outcome of the form shows, and the
// field is not sensitive), every option whose value is among them is
// selected, none when none was sent, and the selected its author writes
// gives way (MultipleInitialRef); before, the author's stay. disabled is
// the condition of the select's own disabled, false when no option writes
// selected of its own: a disabled select sends nothing, and keeps its
// author's selected beside the options marked.
func OpenMultipleRef[D ~bool](ctx context.Context, disabled D) {
	if rc := render.From(ctx); rc != nil {
		rc.OpenMultiple(bool(disabled))
	}
}

// CloseSelectRef is what the generator writes after the options of a bound
// select: the options that follow are no longer its.
func CloseSelectRef(ctx context.Context) {
	if rc := render.From(ctx); rc != nil {
		rc.CloseSelect()
	}
}

// BoundTextRef is what the generator writes as the content of a bound
// textarea that writes none of its own: the text form of the value its
// binding holds, "" when the binding knows none. A text that starts with a
// line break gets one "\n" in front, which HTML drops after <textarea>, so
// the textarea holds the text whole.
func BoundTextRef(ctx context.Context) string {
	rc := render.From(ctx)
	if rc == nil {
		return ""
	}
	text := rc.BoundText()
	if strings.HasPrefix(text, "\n") || strings.HasPrefix(text, "\r") {
		text = "\n" + text
	}
	return text
}
