package ref

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The generated forms of a form's Attrs, Error, Values and Field
// (ui.Form): templstack generate rewrites f.Attrs() to FormRef(ctx, f),
// f.Error(x) to FormError(ctx, f, x), f.Values(v) to FormValues(ctx, f, v)
// and f.Field(x) to FormField(ctx, f, x, kind, own), which need the
// render's context. Go code outside a template calls them itself.

// FormRef returns the attributes of the <form> element of form, a
// ui.Form: method="post", the action, which is the page's path and query
// with _form set to the form's name (an existing _form replaced), and the
// marker data-ts-form="TOKEN [NAME]" by which the runtime submits it in
// place. A form with a file field also gets enctype="multipart/form-data",
// and its marker is [NAME, LIMIT], LIMIT its upload limit in bytes. An
// instance with a key (ui.Form.At) adds _key to the action and has the
// marker [NAME, LIMIT, KEY], LIMIT 0 for a form without a file field. A
// form whose stored file fields upload straight to storage (ui.Direct) has
// the marker [NAME, 0, KEY, FIELDS], KEY "" for the form itself and FIELDS
// the paths of those fields, sorted. A form with sensitive fields
// (ui.Sensitive) has the marker [NAME, LIMIT, KEY, FIELDS, SENSITIVE],
// FIELDS [] without direct uploads and SENSITIVE their paths, sorted. A form
// that declares shards (ui.Refreshes) has the marker [NAME, LIMIT, KEY,
// FIELDS, SENSITIVE, SHARDS], SENSITIVE [] without sensitive fields, and
// one that declares resources [NAME, LIMIT, KEY, FIELDS, SENSITIVE,
// SHARDS, RESOURCES], SHARDS [] without shards; one declared with
// ui.TimeLimit adds TIMELIMIT, 0 for ui.NoLimit, RESOURCES [] without
// resources, and one declared with ui.Action adds ACTION after it,
// TIMELIMIT null for the default; one whose direct uploads declare a hook
// limit (ui.DirectUpload's HookLimit) adds HOOKLIMIT after ACTION, 0 for
// ui.NoLimit, TIMELIMIT and ACTION null for the default and for none. In a shard rendered again (in its own
// answer or in a mutation's), or outside HTTP, the action is "?_form=NAME"
// (and "&_key=KEY"): the runtime posts to the document's URL. A form declared
// with ui.Action has that action, with _form and _key appended, on every
// render alike, and the runtime posts there. In a layout the frame digest
// leaves the address out of an action that is the page's
// (render.Context.CutsAddress). It panics when
// form is no form, and when the form's package is behind middleware that
// did not run for the render's request: a form is submitted only there.
func FormRef(ctx context.Context, form any) templ.Attributer {
	name, key := formName(form, "ref.FormRef")
	if err := render.FormPlaced(ctx, name); err != nil {
		panic("ref.FormRef: " + err.Error())
	}
	attrs := templ.OrderedAttributes{
		{Key: "method", Value: "post"},
		{Key: "action", Value: formAction(ctx, name, key)},
	}
	// The marker's static part is the form's descriptor, which a render in
	// the browser writes the marker from (render.FormDescriptor).
	d := render.DescribeForm(name)
	if d.Direct != nil {
		// Its words for a file not uploaded travel in the table (member u).
		render.From(ctx).UseDirectForm(name)
	}
	if d.Multipart {
		attrs = append(attrs, templ.KeyValue[string, any]{Key: "enctype", Value: "multipart/form-data"})
	}
	marker, _ := json.Marshal(d.Marker(key)) // strings, numbers and null: cannot fail
	attrs = append(attrs, templ.KeyValue[string, any]{Key: "data-ts-form", Value: render.Marker(ctx, string(marker))})
	if render.FormFixedAction(name) == "" && render.From(ctx).CutsAddress() {
		// The address alone: that the form has an action counts.
		cutAttr(ctx, attrs, 1, templ.OrderedAttributes{{Key: "action", Value: ""}})
	}
	return attrs
}

// formAction returns the action of the instance key of the form name in
// the render of ctx: its declared action's (ui.Action) on every render. A
// shard rendered again writes "?_form=NAME" whichever answer carries it,
// its own or a mutation's, whose request has the page's address: one
// content, one digest.
func formAction(ctx context.Context, name, key string) string {
	if action := render.FormFixedAction(name); action != "" {
		return render.FixedFormAction(action, name, key)
	}
	var r *url.URL
	if rc := render.From(ctx); rc != nil && rc.Request != nil && !rc.ShardRender {
		r = rc.Request.URL
	}
	return render.FormAction(r, name, key)
}

// FormError returns the message of field ("" for the form-level error) of
// the failed submission of form, an instance of a form, that the render of
// ctx shows, or "".
func FormError(ctx context.Context, form any, field string) string {
	name, key := formName(form, "ref.FormError")
	if o := render.FormOutcomeOf(ctx, name, key); o != nil {
		return o.Errors[field]
	}
	return ""
}

// FormField returns the attributes of the control of the field path of
// form, an instance of a form (ui.Form.Field): name; after a failed
// submission of the instance that the render of ctx shows, the value it
// gives back by kind, value for a text-like input and checked for a
// checkbox or radio whose own value own decodes to the field's, and, while
// the field has an error, aria-invalid="true" and aria-describedby naming
// its error element (ui.Form.ErrorFor), after hints, the ids of
// ui.DescribedBy, which it names alone otherwise; and the marker
// data-ts-field="TOKEN [CAPTURE, PATH, ID]", or [CAPTURE, PATH, ID, HINTS]
// with hints, HINTS their ids between single spaces, CAPTURE the form as an
// expression's payload captures it, by which the runtime makes the two
// follow the errors in place. kind "" writes no value: a file input, or an
// element with its own value or checked, a binding among them; kind
// "select" and "textarea" write none either, and record the text sent for
// the path, which marks the option sent and fills an empty textarea
// (OptionValueRef, BoundTextRef), as kind "checked" records it, and that
// the instance shows an outcome, for the author's checked on a radio or a
// checkbox (CheckedInitialRef, CheckboxInitialRef);
// kind "password", for a password input, writes none either, and keeps
// what was sent for the field out of the outcome the page's table carries
// (render.FormOutcome.NotePassword). A hidden input gets neither aria attributes nor the marker: kind
// "hidden" writes its value as "value" does, kind "name" (one with its own
// value) the name alone; hints are left out. It panics, naming the form,
// for a path that is no field of the input, for a hint that is no id (empty,
// with ASCII whitespace or no UTF-8), and, on a page that shows a failed
// submission, for a field written both as a password input and as a control
// that shows what was sent (render.FormOutcome.NoteShown).
func FormField(ctx context.Context, form any, path, kind string, own any, hints ...string) templ.Attributer {
	name, key := formName(form, "ref.FormField")
	if !render.KnownField(name, path) {
		panic(fmt.Sprintf("ui: form %q: Field: %q is no field of the input", name, path))
	}
	for _, h := range hints {
		if h == "" || strings.ContainsAny(h, " \t\n\f\r") || !utf8.ValidString(h) {
			panic(fmt.Sprintf("ui: form %q: Field: ui.DescribedBy: %q is no id: write a text without whitespace", name, h))
		}
	}
	id := render.FormErrorID(name, key, path)
	members := []string{path, id}
	if len(hints) > 0 {
		members = append(members, strings.Join(hints, " "))
	}
	attrs := templ.OrderedAttributes{{Key: "name", Value: path}}
	o := render.FormOutcomeOf(ctx, name, key)
	if o != nil {
		switch kind {
		case "value", "hidden", "checked", "select", "textarea":
			o.NoteShown(path)
		case "password":
			o.NotePassword(path)
		}
	}
	if kind == "select" || kind == "textarea" || kind == "checked" {
		formBound(ctx, o, path)
	}
	if o != nil {
		switch kind {
		case "value", "hidden":
			if text := o.FieldText(path); text != "" {
				attrs = append(attrs, templ.KeyValue[string, any]{Key: "value", Value: text})
			}
		case "checked":
			if o.FieldChecked(path, fmt.Sprint(own)) {
				attrs = append(attrs, templ.KeyValue[string, any]{Key: "checked", Value: true})
			}
		}
	}
	if kind == "hidden" || kind == "name" {
		return attrs
	}
	if o != nil {
		if _, invalid := o.Errors[path]; invalid {
			attrs = append(attrs, templ.KeyValue[string, any]{Key: "aria-invalid", Value: "true"})
			hints = append(slices.Clip(hints), id) // the error's id last
		}
	}
	if len(hints) > 0 {
		attrs = append(attrs, templ.KeyValue[string, any]{Key: "aria-describedby", Value: strings.Join(hints, " ")})
	}
	// [CAPTURE, PATH, ID] or [CAPTURE, PATH, ID, HINTS]: the form captured
	// as an expression captures it, so the page's table holds the errors its
	// state starts from.
	captured, err := encodePayload(ctx, "Field", []any{form})
	if err != nil {
		panic(err)
	}
	tail, _ := json.Marshal(members) // valid UTF-8: cannot fail
	marker := captured[:len(captured)-1] + "," + string(tail[1:])
	return append(attrs, templ.KeyValue[string, any]{Key: "data-ts-field", Value: render.Marker(ctx, marker)})
}

// formBound records, for the options of a select and the content of a
// textarea (render.Context.BoundTexts), the texts the failed submission o
// sent for path, whatever the field's type (render.FormOutcome.FieldTexts),
// the first of which a select or textarea shows and every one a multiple
// select, given unless the field is sensitive, or that the render knows
// none: without one, or for a field it did not send, whose select keeps the
// author's selected (OptionInitialRef).
func formBound(ctx context.Context, o *render.FormOutcome, path string) {
	rc := render.From(ctx)
	switch {
	case rc == nil:
	case o == nil:
		rc.Bound("", false)
	default:
		rc.BoundTexts(o.FieldTexts(path), !o.Sensitive(path))
		rc.BoundOutcome()
	}
}

// FormValues returns the input of the failed submission of form, an
// instance of a form, that the render of ctx shows, or else initial.
func FormValues[T any, F interface{ Values(T) T }](ctx context.Context, form F, initial T) T {
	name, key := formName(form, "ref.FormValues")
	if o := render.FormOutcomeOf(ctx, name, key); o != nil {
		if v, ok := o.Input.Interface().(T); ok {
			return v
		}
	}
	return initial
}

// UseForm notes, for the page's signal table, that a block the browser
// renders again writes the attributes of form, an instance of a form: the
// table then carries the form's descriptor (member d), from which that
// render writes them. Generated code calls it right before such a block's
// BlockOpen; it panics when form is no form.
func UseForm(ctx context.Context, form any) {
	name, _ := formName(form, "ref.UseForm")
	render.From(ctx).UseForm(name)
}

// formName returns the name and the key of form, and panics, naming
// caller, when it is no form.
func formName(form any, caller string) (name, key string) {
	name, key, ok := render.FormOf(form)
	if !ok {
		panic(caller + ": the value is not a ui.Form")
	}
	return name, key
}

// formCaptures returns captures with every form in the payload form
// [NAME, ERRORS], or [NAME, KEY, ERRORS] for an instance with a key: the
// errors of its failed submission that the render of ctx shows, from which
// the browser's state of the instance starts.
func formCaptures(ctx context.Context, captures []any) []any {
	if !slices.ContainsFunc(captures, func(c any) bool { _, _, ok := render.FormOf(c); return ok }) {
		return captures
	}
	out := slices.Clone(captures)
	for i, c := range out {
		if name, key, ok := render.FormOf(c); ok {
			entry := render.FormCapture{Name: name, Key: key}
			if o := render.FormOutcomeOf(ctx, name, key); o != nil {
				entry.Errors = o.Errors
			}
			out[i] = entry
		}
	}
	return out
}
