package api

import (
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
)

// ValueHandlerCases are the functions of on.Flash and on.Failure, which
// take the framework's value instead of an event.
var ValueHandlerCases = map[string]any{
	"flashReset":     func(f on.FlashMessage) { label.Set(f.Kind + ":" + f.Text); signup.Reset() },
	"failureCancel":  func(f on.RequestFailure) { count.Set(f.Status / 100); signup.Cancel() },
	"failureReset":   func(f on.RequestFailure) { signup.Reset() },
	"failureUnnamed": func(on.RequestFailure) { count.Set(count.Get() + 1) },
	"failureCall":    func(f on.RequestFailure) { count.Set(double.Call(f.Status)) },
	"flashAssign":    func(f on.FlashMessage) { f.Text = "x"; label.Set(f.Text) },
	"flashDispatch":  func(f on.FlashMessage) { rx.Dispatch("app:toast", f.Text) },
	"failureNested": func(f on.RequestFailure) {
		later := func() { rx.Dispatch("app:down") }
		later()
	},
}
