// Package statekeys is a route tree of a page whose States are seeded from
// constants, from keys of URL state, through a Derived value, and from what
// the generator cannot classify: it marks each by its seed.
package statekeys

import (
	"context"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// start is a constant seed.
const start = 3

// fromContext is a helper the generator does not follow.
func fromContext(ctx context.Context) string { return "" }

// kind is a value of a type a type switch tells.
var kind any = 1

// double is a package-level function.
func double(n int) int { return 2 * n }

// goOpen makes a State in a Go file: no wrapper, unknown.
func goOpen(ctx context.Context) rx.Signal[bool] { return rx.State(ctx, false) }

// docTitle is the title of the document id.
func docTitle(id int) string { return "doc " + strconv.Itoa(id) }

// goFeed is a component written in Go: it renders Editor once for each
// title of its list, which the generator does not read.
func goFeed() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, title := range []string{"a", "b"} {
			if err := Editor(title).Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

// goRepeat is a component written in Go that renders its children twice.
func goRepeat() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for range 2 {
			if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

// shelf has a method that returns a component.
type shelf struct{ title string }

// Item renders Editor with the shelf's title.
func (s shelf) Item() templ.Component { return Editor(s.title) }

// books is a shelf.
var books = shelf{"books"}

// current is a package-level variable, which a handler may change between
// two renders.
var current = "current"

// defaultLabel returns a label from somewhere.
func defaultLabel() string { return current }

// named is a constant of a named string type.
type named string

// plainName is a constant of a named type.
const plainName named = "plain"

// tag is the options of Tagged.
type tag struct{ Name string }

// plainBox is a component value in a package-level variable.
var plainBox = Labeled("box")

// rename is a procedure, a handle: the same object on every render.
var rename = ui.NewProc1("statekeys.rename", func(cx *ui.Cx, s string) string { return s })

// toHTML renders c into a string: a Go function given a component.
func toHTML(ctx context.Context, c templ.Component) string {
	var b strings.Builder
	_ = c.Render(ctx, &b)
	return b.String()
}

// discard is where a statement renders a component into nothing.
var discard io.Writer = io.Discard

// noteOf renders Editor with ctx into a note: a Go function given the
// template's ctx, whose render makes Editor's State.
func noteOf(ctx context.Context) string { return toHTML(ctx, Editor("note")) }

// cardKit holds a function that renders.
type cardKit struct{ render func(string) string }

// holder holds a ctx: its String renders Editor with it.
type holder struct{ ctx context.Context }

// String renders Editor with the ctx h holds.
func (h holder) String() string { return noteOf(h.ctx) }

// loadHolder returns a value that holds ctx.
func loadHolder(ctx context.Context) holder { return holder{ctx} }

// apply calls f with s.
func apply(f func(string) string, s string) string { return f(s) }

// record is data of a type that cannot hold a context.
type record struct {
	Title string
	Count int
}

// Upper is the record's title in capitals.
func (r record) Upper() string { return strings.ToUpper(r.Title) }

// loadRecord loads the record id.
func loadRecord(ctx context.Context, id int) record { return record{Title: docTitle(id)} }

// drain calls the function ch holds with s.
func drain(ch chan func(string) string, s string) string { return (<-ch)(s) }

// deferredRows are the rows Deferred renders when it returns.
func deferredRows() []string { return []string{"a", "b"} }
