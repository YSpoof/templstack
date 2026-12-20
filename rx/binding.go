package rx

import (
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// Bind binds a form field to a signal in both directions, spread into the
// element: <input type="text" { Bind(name)... }/>. The browser picks the
// binding by the element and the signal's type: a text input, textarea or
// select with a string signal, a checkbox with a bool signal, a number or
// range input with an int or float64 signal, a details element with a bool
// signal, its open state. The field follows the signal and the signal
// follows what the user enters; text that does not parse as the signal's
// number type leaves the signal unchanged. A string signal also binds to a
// number or range input: it holds the text the browser reports, "" while the
// text is not a number. A details element writes the signal each time it
// opens or closes, whoever opened or closed it. The server writes the
// field's state: value with the text form of the signal's value, checked for
// a true bool signal, or open on a details element. On a select it marks
// the first option that holds the value selected (write no selected there;
// OptionValue), and an empty textarea gets the value as its content.
// `templstack generate` rewrites Bind to ref.BindRef, which takes the
// template's ctx; unrewritten it fails the render.
//
// On a text input, a textarea, a number or a range input, one option makes
// the write to the signal wait: Bind(q, Debounce(300*time.Millisecond)) or
// Bind(q, Lazy). The field shows what the visitor types at once.
func Bind[T ~string | ~bool | ~int | ~float64](s Signal[T], options ...BindOption) templ.Attributer {
	return unrewritten("rx.Bind")
}

// BindAt binds a form field to one field of a row of a slice signal, in both
// directions, spread into the element: <input { BindAt(items, key,
// "Price")... }/>. The row is the first whose Key field equals key, found at
// every read and every write, never by its position, so the binding follows
// its row when rows are added, removed or renumbered. Key is an int or a
// string, and key has its type. The field is named by a string: a field of
// the row that is a string, bool, int or float64 other than Key. Elements,
// options and parse rules are Bind's for a signal of the field's type. A
// write replaces that one row in a new slice and sets the signal. A key that
// no row has shows the field's zero value, and what is written to it is
// dropped. The server writes the field's state from the row, as Bind does:
// value or checked, the option that holds the value selected, an empty
// textarea's content. The field name is a constant in a template; code
// that passes a variable must not take it from the visitor. `templstack
// generate` rewrites BindAt to ref.BindAtRef and checks a constant field
// name against the row type; unrewritten it fails the render.
func BindAt[R any, K ~int | ~string](rows Signal[[]R], key K, field string, options ...BindOption) templ.Attributer {
	return unrewritten("rx.BindAt")
}

// BindField binds a form field to one field of the struct a signal holds,
// in both directions, spread into the element: <input { BindField(car,
// "Model")... }/>. The field is named by a string and follows BindAt's
// rule: a field the struct declares itself that is a string, bool, int or
// float64. Elements, options and parse rules are Bind's for a signal of the
// field's type. A write sets the signal to a copy of the struct with that
// one field changed. The server writes the field's state from the struct,
// as Bind does, on a select and a textarea too. The field name is a constant in
// a template; code that passes a variable must not take it from the
// visitor. `templstack generate` rewrites BindField to ref.BindFieldRef and
// checks a constant field name against the struct type; unrewritten it
// fails the render.
func BindField[T any](s Signal[T], field string, options ...BindOption) templ.Attributer {
	return unrewritten("rx.BindField")
}

// BindGroup binds a radio button to a string signal: the button is checked
// while the signal equals value, and checking it sets the signal to value.
// <input type="radio" name="size" { BindGroup(size, "small")... }/>
// `templstack generate` rewrites it to ref.BindGroupRef.
func BindGroup(s Signal[string], value string) templ.Attributer { return unrewritten("rx.BindGroup") }

// OptionValue writes an option's value v, spread into the option, plus
// selected when the nearest bound select around it holds v and no option
// before had it: <option { OptionValue(c)... }>{ c }</option>. Outside a
// bound select it writes the value alone. The generator writes it itself on
// every option of a bound select that the template shows; a component that
// makes options for a bound select writes it. `templstack generate`
// rewrites it to ref.OptionValueRef; unrewritten it fails the render.
func OptionValue[T ~string | ~int](v T) templ.Attributer { return unrewritten("rx.OptionValue") }

// BindOption makes the write of a two-way binding to its signal wait. A
// pending write is made before a handler of the same element runs and
// before the field's form is submitted, and dropped when the element's part
// of the page is released.
type BindOption struct{ text string }

// String returns the option as the binding's marker carries it: "lazy" or
// "debounce:300".
func (o BindOption) String() string { return o.text }

// Lazy writes the signal when the field reports a change (on leaving it, or
// on Enter in a text input), not on each keystroke.
var Lazy = BindOption{"lazy"}

// Debounce writes the signal d after the visitor stopped typing, and at
// once when the field reports a change. d is a whole number of
// milliseconds from 1ms to an hour.
func Debounce(d time.Duration) BindOption {
	ms, err := render.DelayText(d)
	if err != nil {
		return BindOption{"debounce:" + d.String()} // refused by ref.BindRef
	}
	return BindOption{"debounce:" + ms}
}
