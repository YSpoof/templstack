package ref

import (
	"context"
	"reflect"
	"slices"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// BindRef is the generated form of Bind: the field's state and the marker
// data-ts-model="TOKEN [SIGNAL]". Go code outside a template, a helper that
// returns attributes for example, calls BindRef with its ctx where a
// template writes Bind. ctx is the template's, for the token and
// for the check that the signal belongs to this render; it panics on a
// signal of another render, because an Attributer cannot return an error.
// It writes the value attribute, which a textarea and a select do not
// have, and which an input that writes its own would have twice, or for a
// bool signal checked, which a checkbox that writes its own would have
// twice: the generator writes BindContentRef there, but a helper cannot
// know the element it is spread into, so a helper for such an element
// calls BindContentRef itself. options are Bind's, written after the payload:
// data-ts-model="TOKEN [SIGNAL] OPTIONS".
func BindRef[T ~string | ~bool | ~int | ~float64](ctx context.Context, s rx.Signal[T], options ...rx.BindOption) templ.Attributer {
	var attrs templ.OrderedAttributes
	if v := reflect.ValueOf(s.Get()); checkbox("rx.Bind", v, options) {
		attrs = templ.OrderedAttributes{{Key: "checked", Value: v.Bool()}, model(ctx, "rx.Bind", nil, s)}
	} else {
		attrs = templ.OrderedAttributes{{Key: "value", Value: render.Format(s.Get())}, model(ctx, "rx.Bind", options, s)}
	}
	liveAttrs(ctx, attrs, 0, nil, []any{s})
	return attrs
}

// checkbox reports whether v, a bound value, is a bool, which a checkbox
// shows. It panics on options there, in the message of call, the template's
// name of the binding.
func checkbox(call string, v reflect.Value, options []rx.BindOption) bool {
	if v.Kind() != reflect.Bool {
		return false
	}
	if len(options) > 0 {
		panic(call + ": a checkbox or details element writes its signal at once; Lazy and Debounce apply to text and number fields")
	}
	return true
}

// BindContentRef is the generated form of Bind on a textarea, a select, an
// input that writes its own value attribute and a checkbox that writes its
// own checked: the marker alone. The template writes the initial state,
// the content between the textarea's tags, selected on the matching
// option, the input's value or checked, from the same value.
func BindContentRef[T ~string | ~bool | ~int | ~float64](ctx context.Context, s rx.Signal[T], options ...rx.BindOption) templ.Attributer {
	checkbox("rx.Bind", reflect.ValueOf(s.Get()), options) // panics on options for a checkbox
	return templ.OrderedAttributes{model(ctx, "rx.Bind", options, s)}
}

// OpenRef is the generated form of Bind, BindAt and BindField on a details
// element: the bool form's attributes with checked written as open, the
// element's state. A Go helper for a details wraps its binding in it:
// ref.OpenRef(ref.BindRef(ctx, more)). It panics on a binding of a value
// that is no bool, which writes no checked.
func OpenRef(a templ.Attributer) templ.Attributer {
	open := slices.Clone(a.Items())
	i := slices.IndexFunc(open, func(item templ.KeyValue[string, any]) bool { return item.Key == "checked" })
	if i < 0 {
		panic("ref.OpenRef: a binding on <details> takes a bool: its open state")
	}
	open[i].Key = "open"
	return templ.OrderedAttributes(open)
}

// BindGroupRef is the generated form of BindGroup, with the marker
// data-ts-model="TOKEN [SIGNAL, VALUE]", checked as BindRef checks. Go code
// outside a template calls it where a template writes BindGroup.
func BindGroupRef(ctx context.Context, s rx.Signal[string], value string) templ.Attributer {
	attrs := templ.OrderedAttributes{
		{Key: "value", Value: value},
		{Key: "checked", Value: s.Get() == value},
		model(ctx, "rx.Bind", nil, s, value),
	}
	liveAttrs(ctx, attrs, 1, nil, []any{s})
	return attrs
}

// model is the attribute data-ts-model of a binding, whose first capture is
// the signal, with options after the payload. It panics on a signal of
// another render, a payload that cannot be encoded and options a binding
// may not have, in the message of call, the template's name of the binding.
func model(ctx context.Context, call string, options []rx.BindOption, captures ...any) templ.KeyValue[string, any] {
	if err := foreign(ctx, captures); err != nil {
		panic(call + ": " + err.Error())
	}
	payload, err := render.From(ctx).Payload(captures)
	if err != nil {
		panic(call + ": " + err.Error())
	}
	switch {
	case len(options) > 1:
		panic(call + ": a binding takes one option, Lazy or Debounce")
	case len(options) == 1:
		if err := render.ValidModelOptions(options[0].String()); err != nil {
			panic(call + ": " + err.Error())
		}
		payload += " " + options[0].String()
	}
	return templ.KeyValue[string, any]{Key: "data-ts-model", Value: render.Marker(ctx, payload)}
}
