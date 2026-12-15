package rx

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The markers are what a templ file calls for reactive content. Their
// arguments are ordinary Go, so the compiler and the editor check them;
// `templstack generate` translates each argument to JavaScript and rewrites the
// call to its generated form in package rx/ref (TextRef, AttrRef, OnRef, ...). A marker that
// reaches run time unrewritten fails the render: its template was generated
// by plain `templ generate`, or it stands in Go code outside a template,
// which the generator does not rewrite.

// handWritten are the generated forms that Go code outside a template
// writes itself; the other markers need a translated expression.
var handWritten = map[string]string{
	"rx.Bind":      "ref.BindRef(ctx, s) of package github.com/yspoof/templstack/rx/ref",
	"rx.BindAt":    "ref.BindAtRef(ctx, rows, key, field) of package github.com/yspoof/templstack/rx/ref",
	"rx.BindField": "ref.BindFieldRef(ctx, s, field) of package github.com/yspoof/templstack/rx/ref",
	"rx.BindGroup": "ref.BindGroupRef(ctx, s, value) of package github.com/yspoof/templstack/rx/ref",
}

// notRewritten is the message of the marker name reaching run time.
func notRewritten(name string) string {
	where := "the call has to stand in a template, because " + name + " needs an expression that `templstack generate` translates"
	if form, ok := handWritten[name]; ok {
		where = "write " + form + " there instead"
	}
	return name + render.StockTempl + where
}

// Text marks a reactive text: @Text(count.Get() + 1). The server renders
// the value's text form; the browser keeps it up to date when a signal the
// expression reads changes.
func Text[T render.Scalar](v T) templ.Component { return unrewritten("rx.Text") }

// Attr marks a reactive attribute, spread into an element:
// <p { Attr("hidden", !open.Get())... }>. A bool value adds or removes
// the attribute; any other value is written as its text form.
func Attr[T render.Scalar](name string, v T) templ.Attributer { return unrewritten("rx.Attr") }

// Attrs marks several reactive attributes in one spread, as pairs of a
// name and a scalar value: { Attrs("hidden", a, "title", b)... }.
func Attrs(pairs ...any) templ.Attributer { return unrewritten("rx.Attrs") }

// unrewritten is the component or the attribute list of a marker that was
// not rewritten. The component fails the render. An Attributer cannot return
// an error, so it panics when templ renders it; Page turns the panic into a
// failed render.
type unrewritten string

func (u unrewritten) Render(context.Context, io.Writer) error {
	return errors.New(notRewritten(string(u)))
}

func (u unrewritten) Items() []templ.KeyValue[string, any] { panic(notRewritten(string(u))) }
