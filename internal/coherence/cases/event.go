package cases

import (
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
)

// Toast is a toast built from a flash.
type Toast struct{ Kind, Text string }

// Events covers handlers that read an rx.Event, the handler of two ints of
// on.SizeChange, and those of on.Flash and on.Failure, which take a struct
// of package on.
var Events = map[string]any{
	"eventValue":   func(e rx.Event, name rx.Signal[string]) { name.Set(e.Value()) },
	"eventChecked": func(e rx.Event, on rx.Signal[bool]) { on.Set(e.Checked()) },
	"eventEnterKey": func(e rx.Event, count rx.Signal[int]) {
		if e.Key() == "Enter" {
			count.Set(count.Get() + 1)
		}
	},
	// PreventDefault is a statement that the rest of the handler runs
	// around, before and after it, alike on both sides.
	"eventPreventOnEnter": func(e rx.Event, count rx.Signal[int]) {
		count.Set(count.Get() + 1)
		if e.Key() == "Enter" {
			e.PreventDefault()
			count.Set(count.Get() * 10)
		}
	},
	"eventValueLength": func(e rx.Event, size rx.Signal[int]) { size.Set(len(e.Value())) },
	// The handler of on.SizeChange: two ints, in order.
	"sizeWidthHeight": func(w, h int, area rx.Signal[int]) { area.Set(w*1000 + h) },
	// The handlers of on.Flash and on.Failure: a struct of package on,
	// read by its fields, Status an int.
	"flashFields": func(f on.FlashMessage, last rx.Signal[string]) { last.Set(f.Kind + ":" + f.Text) },
	"failureStatus": func(f on.RequestFailure, code rx.Signal[int], text rx.Signal[string]) {
		code.Set(f.Status / 100)
		text.Set(f.Kind + " " + f.Name + " " + rx.Format(f.Status) + " " + f.Reason)
	},
	"flashAppend": func(f on.FlashMessage, toasts rx.Signal[[]Toast]) {
		toasts.Set(rx.Append(toasts.Get(), Toast{Kind: f.Kind, Text: f.Text}))
	},
	// Assigning a field changes the handler's own copy.
	"flashAssign": func(f on.FlashMessage, last rx.Signal[string]) {
		f.Text = "x" + f.Text
		last.Set(f.Text + f.Kind)
	},
}
