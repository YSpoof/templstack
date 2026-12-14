package ref

import (
	"context"
	"encoding/json/v2"
	"net/url"
	"slices"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The generated forms of a form's Attrs, Error and Values (ui.Form):
// templstack generate rewrites f.Attrs() to FormRef(ctx, f), f.Error(x) to
// FormError(ctx, f, x) and f.Values(v) to FormValues(ctx, f, v), which need
// the render's context. Go code outside a template calls them itself.

// FormRef returns the attributes of the <form> element of form, a
// ui.Form: method="post", the action, which is the page's path and query
// with _form set to the form's name (an existing _form replaced), and the
// marker data-ts-form="TOKEN [NAME]" by which the runtime submits it in
// place. A form with a file field also gets enctype="multipart/form-data",
// and its marker is [NAME, LIMIT], LIMIT its upload limit in bytes. In a
// shard rendered again, or outside HTTP, the action is "?_form=NAME": the
// runtime posts to the document's URL. It panics when
// form is no form, and when the form's package is behind middleware that
// did not run for the render's request: a form is submitted only there.
func FormRef(ctx context.Context, form any) templ.Attributer {
	name := formName(form, "ref.FormRef")
	if err := render.FormPlaced(ctx, name); err != nil {
		panic("ref.FormRef: " + err.Error())
	}
	attrs := templ.OrderedAttributes{
		{Key: "method", Value: "post"},
		{Key: "action", Value: formAction(ctx, name)},
	}
	entry := []any{name}
	if limit, multipart := render.FormUpload(name); multipart {
		attrs = append(attrs, templ.KeyValue[string, any]{Key: "enctype", Value: "multipart/form-data"})
		entry = append(entry, limit)
	}
	marker, _ := json.Marshal(entry) // a name and a number: cannot fail
	return append(attrs, templ.KeyValue[string, any]{Key: "data-ts-form", Value: render.Marker(ctx, string(marker))})
}

// formAction returns the action of the form name in the render of ctx.
func formAction(ctx context.Context, name string) string {
	var r *url.URL
	if rc := render.From(ctx); rc != nil && rc.Request != nil {
		r = rc.Request.URL
	}
	return render.FormAction(r, name)
}

// FormError returns the message of field ("" for the form-level error) of
// the failed submission of form that the render of ctx shows, or "".
func FormError(ctx context.Context, form any, field string) string {
	if o := render.FormOutcomeOf(ctx, formName(form, "ref.FormError")); o != nil {
		return o.Errors[field]
	}
	return ""
}

// FormValues returns the input of the failed submission of form that the
// render of ctx shows, or else initial.
func FormValues[T any, F interface{ Values(T) T }](ctx context.Context, form F, initial T) T {
	if o := render.FormOutcomeOf(ctx, formName(form, "ref.FormValues")); o != nil {
		if v, ok := o.Input.Interface().(T); ok {
			return v
		}
	}
	return initial
}

// formName returns the name of form, and panics, naming caller, when it is
// no form.
func formName(form any, caller string) string {
	name, ok := render.FormOf(form)
	if !ok {
		panic(caller + ": the value is not a ui.Form")
	}
	return name
}

// formCaptures returns captures with every form in the payload form
// [NAME, ERRORS]: the errors of its failed submission that the render of
// ctx shows, from which the browser's state of the form starts.
func formCaptures(ctx context.Context, captures []any) []any {
	if !slices.ContainsFunc(captures, func(c any) bool { _, ok := render.FormOf(c); return ok }) {
		return captures
	}
	out := slices.Clone(captures)
	for i, c := range out {
		if name, ok := render.FormOf(c); ok {
			entry := render.FormCapture{Name: name}
			if o := render.FormOutcomeOf(ctx, name); o != nil {
				entry.Errors = o.Errors
			}
			out[i] = entry
		}
	}
	return out
}
