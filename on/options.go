package on

import (
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// Option changes how a handler runs. Options follow the handler's function:
//
//	<input { on.KeyDown(func() { save.Call(text.Get()) }, on.Keys("ctrl", "s"), on.Prevent)... }/>
//
// When the event fires, the filters come first, in this order: Self,
// NotEditable, Outside, Keys. An event that fails one has no other effect.
// Then Prevent and Stop act on the event at once, also for a debounced or
// throttled handler; Once removes the listener; and the handler runs, at
// once or after its delay.
// Each option is written in the handler's call, each at most once: `templstack
// generate` reads them there and refuses an option held in a variable, a
// duration that is not a constant and the combinations that make no sense.
type Option struct{ text string }

// String returns the option as the handler's marker carries it, such as
// "prevent" or "debounce:300".
func (o Option) String() string { return o.text }

var (
	// Prevent calls preventDefault on the event: a form's submit without
	// the page reload, a link handled in place.
	Prevent = Option{"prevent"}
	// Stop calls stopPropagation on the event: a click inside a clickable
	// row does not reach the row.
	Stop = Option{"stop"}
	// Once removes the listener after the first event that passes the
	// filters.
	Once = Option{"once"}
	// Self runs the handler only for an event whose target is the element
	// itself, not an element inside it: a modal's backdrop.
	Self = Option{"self"}
	// Capture listens in the capture phase, before the elements inside see
	// the event; focus and scroll of descendants, which do not bubble,
	// reach it then.
	Capture = Option{"capture"}
	// Passive tells the browser the handler never prevents the default
	// action, so wheel and touchmove listeners do not hold up scrolling.
	// It cannot stand with Prevent.
	Passive = Option{"passive"}
	// Outside runs the handler for an event of its type whose target is
	// outside the element, while the element is in the page and shown: a
	// dropdown or popover that closes on a click elsewhere.
	Outside = Option{"outside"}
	// NotEditable leaves typing alone: the handler does not run, and
	// Prevent does not act, when the event comes from a text field, a
	// <textarea>, a <select> or editable content (contenteditable). A
	// window shortcut on the space key no longer swallows a space typed in a
	// field:
	//
	//	{ on.Window(on.KeyDown(func() { paused.Set(!paused.Get()) }, on.Keys("space"), on.Prevent, on.NotEditable))... }
	//
	// A text field is an <input> of any type but checkbox, radio, button,
	// submit, reset, range, color, file and image. The event's target is
	// the first node of its composed path, so a field inside an open shadow
	// root counts too; inside a closed one the host stands there, and the
	// handler runs. A focused button, checkbox, link or <summary> is no
	// typing: the shortcut runs there, and Prevent takes the key from it
	// (docs/handleroptions.md).
	NotEditable = Option{"notEditable"}
	// BeforeFetch is an option of on.Leave only: a navigation in place that
	// leaves the page waits for the handler (at most 2 seconds) before it
	// fetches the destination, and does not use a copy fetched ahead, so
	// the destination's render sees what the handler saved.
	BeforeFetch = Option{"beforeFetch"}
)

// Debounce runs the handler d after the last event, with that event:
// a search box that asks once the visitor stops typing. d is a constant
// whole number of milliseconds from 1ms to an hour.
func Debounce(d time.Duration) Option { return delay("debounce", d) }

// Throttle runs the handler at the first event, then at most once per d,
// with one more run at the end of a period in which events fired, with the
// latest one: scroll and pointer tracking. d is as for Debounce.
func Throttle(d time.Duration) Option { return delay("throttle", d) }

// Keys runs a keyboard handler only for one key with exactly the modifiers
// listed: on.Keys("ctrl", "s"), on.Keys("escape"). Names are lower case:
// the modifiers ctrl, alt, shift and meta, and one of enter, escape, tab,
// space, backspace, delete, insert, home, end, pageup, pagedown, arrowup,
// arrowdown, arrowleft, arrowright, f1 to f12, a to z (either case) and 0
// to 9.
func Keys(keys ...string) Option {
	text, err := render.CanonicalKeys(keys)
	if err != nil {
		return Option{"keys:" + strings.Join(keys, "+")} // refused where the marker is written
	}
	return Option{"keys:" + text}
}

func delay(name string, d time.Duration) Option {
	ms, err := render.DelayText(d)
	if err != nil {
		return Option{name + ":" + d.String()} // refused where the marker is written
	}
	return Option{name + ":" + ms}
}
