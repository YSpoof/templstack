# Handler options

What follows a handler's function, `on.Prevent`, `on.Keys`, `on.Outside`,
`on.NotEditable`, `on.Debounce` and the others; the options of `Bind`; and
`e.PreventDefault()` for a handler that prevents only sometimes. Handlers
themselves are in `docs/templates.md` and `docs/expressionhandlers.md` ("Events"),
window and document events in `docs/handlers.md`.

```templ
<form { on.Submit(func() { n.Set(n.Get() + 1) }, on.Prevent)... }>
	<input type="search" { Bind(q, Debounce(wait))... } { on.KeyDown(func(e Event) { q.Set(e.Key()) }, on.Keys("enter", "shift"), on.Prevent, on.Stop)... }/>
</form>
<div { on.Click(func() { open.Set(false) }, on.Once, (on.Outside), on.Throttle(time.Second))... }></div>
<p { on.Window(on.KeyDown(func() { open.Set(false) }, on.Keys("escape"))) ... } { on.Document(on.Scroll(func() { n.Set(1) }, on.Passive, on.Debounce(100*time.Millisecond)))... }></p>
```

(`internal/templgen/testdata/golden/handleroptions`.) Options follow a
handler's function, in any order, each at most once:

| Option | Effect |
| --- | --- |
| `on.Prevent` | `preventDefault()`: a form's submit without the reload; every time (to decide in the handler, see Preventing only sometimes) |
| `on.Stop` | `stopPropagation()` |
| `on.Once` | removes the listener after the first event that passes the filters; a shard rendered again binds a kept element anew, so it listens once more after it (also `on.Visible` with `on.Once`; `on.Mount` runs once per element) |
| `on.Self` | only an event whose target is the element itself (a backdrop) |
| `on.Capture` | listens in the capture phase |
| `on.Passive` | a passive listener, for `wheel` and `touchmove` |
| `on.Outside` | an event of that type outside the element, while it is in the page and shown |
| `on.Debounce(d)` | runs `d` after the last event, with that event |
| `on.Throttle(d)` | runs at once, then at most once per `d`, with one more run with the latest event |
| `on.Keys(keys...)` | one key with exactly the modifiers listed |
| `on.NotEditable` | not an event from where the visitor types: a text field, a `<textarea>`, a `<select>`, editable content |

When the event fires the filters come first, in this order: `Self`,
`NotEditable`, `Outside`, `Keys`. An event that fails one has no other
effect, so `on.Keys("enter"), on.Prevent` prevents Enter only. Then `Prevent` and `Stop` act at once, also on a
debounced or throttled handler; `Once` removes the listener; the handler
runs, at once or delayed. A debounced or throttled handler's pending run
is dropped when its content is updated (a shard swapped in, a block or a
row rendered again, a navigation) or released. What must not be lost is a
value: bind it (`Bind(s, Debounce(d))`) and act in an `Effect`: a waiting
write survives the update. `on.Outside` listens on the document in the capture
phase; spread it on an element that holds both a dropdown and its toggle
button, or the button's click closes the dropdown before reopening it.

`on.NotEditable` is for shortcuts of the window or the document: without it,
`on.Window(on.KeyDown(toggle, on.Keys("space"), on.Prevent))` also swallows
a space typed in a search field. With it, an event whose target (the first
node of `composedPath()`, so also a field inside an open shadow root) is an
`<input>` of any type but checkbox, radio, button, submit, reset, range,
color, file and image, a `<textarea>`, a `<select>` or inside
`contenteditable` content runs nothing, and `on.Prevent` leaves it alone.
A field inside a closed shadow root is not seen: the first node of the path
is then the host, and the handler runs. An `<option>` of a list box, and an
SVG element inside `contenteditable` content, are not typing either.

Everything else runs the shortcut, and `on.Prevent` takes the space from
it: a focused button, checkbox or `<summary>` is not pressed, and the page
does not scroll from a focused link. Return early for them, with `e.PreventDefault()` in place
of `on.Prevent` (`docs/expressionhandlers.md`, Events), or bind the shortcut to
another key:

```templ
{ on.Window(on.KeyDown(func(e Event) {
	if e.TargetMatches("button, a, input, summary") {
		return
	}
	e.PreventDefault()
	paused.Set(!paused.Get())
}, on.Keys("space"), on.NotEditable))... }
```

A duration is a constant whole number of milliseconds, from 1ms to one hour.
`on.Keys` takes lower-case names: the modifiers `ctrl`, `alt`, `shift`,
`meta`, and one key among `enter`, `escape`, `tab`, `space`, `backspace`,
`delete`, `insert`, `home`, `end`, `pageup`, `pagedown`, the four arrows
(`arrowup`, ...), `f1` to `f12`, `a` to `z` (either case) and `0` to `9`.
`on.Keys("s")` does not run for ctrl+s, and with shift a digit gives another
character, so `on.Keys("shift", "1")` never runs. The generator refuses
(`testdata/errors/handleroptions`):

```
an option of a handler is written in the handler's call: a variable of package on such as on.Prevent, or on.Debounce, on.Throttle or on.Keys with constant arguments
the duration of on.Debounce has to be a constant, such as 300*time.Millisecond
a duration is a whole number of milliseconds from 1ms to 1h, not 1.5ms
"return" is not a key name: a key is one of ctrl, alt, shift, meta, enter, escape, tab, space, ...
on.Once is given twice
on.Passive and on.Prevent cannot stand together: a passive listener cannot prevent the default action
on.Debounce and on.Throttle cannot stand together: a handler is delayed one way
on.Outside cannot stand with on.Stop, which would act on an event meant for another element
on.Outside needs an element to be outside of, but a handler of on.Window listens on the window, which has none
on.Keys filters keyboard events (keydown, keyup, keypress), not click
```

## The options of Bind

`Bind` takes one option: `Bind(q, Debounce(300*time.Millisecond))` writes the
signal once the visitor stopped typing for 300 ms, and at once on `change`;
`Bind(q, Lazy)` writes it only as the field is left or on Enter (`change`). In
markup the browser renders (a block, a page's view), write the option in the
call, as these two are, with a constant duration: one from a variable or a
function of your own stops it (`docs/structurebodies.md`).

`templstack generate` refuses at the call, in the server's words, what the
server refuses at every render: more than one option (`rx.Bind: a binding takes
one option, Lazy or Debounce`), any option on a bool signal or a field known to
be a bool, a `Debounce` of a constant outside 1ms to 1h or not in whole
milliseconds, and `BindOption{}`; the same for `BindField` and `BindAt`.
Outside markup the browser renders, a single variable or function result, a
duration that is no constant and a slice (`Bind(q, opts...)`) are accepted, and
the server checks their value at render.

The field shows the typing at once; only the signal waits. A pending write is
made before a handler of the same element runs (an Enter handler reads what was
typed), before any handler while the field has the focus (a ctrl+s shortcut on
the window) and before the form's `submit` reaches any handler.
The focused field's write is made at the submission of any form of the page, as
it is before any handler: also of one the field is not in, which a script
submits with `requestSubmit()`, and also when the page then prevents the
submission. That write renders at once: where it makes a block take the
submitted form out of the page (`if text == "" { <form>…</form> }`), a
submission the browser makes itself is dropped, of a visitor and of a script
alike (a GET form the runtime follows in place still navigates); keep a form
that is being submitted in the page.
A render that moves the focused field, such as a list put in another order,
makes no write: the field keeps the focus and its text, and the write waits on.
A browser without `moveBefore` takes the field out and puts it in again, with
these exceptions:

- the field may tell `change`, `blur` and `focusout` as it is moved. A handler
  of the field or of an element around it that hears one of them runs, and the
  write is made for it first;
- a field that does not get the focus back is written after the render;
- Enter with nothing more typed since the move tells no `change`, so a `Lazy`
  field writes nothing until it is left, unless a key handler hears the Enter
  or it submits the field's form.

A press on another control takes the focus from the field, so its `change`
comes with the button still down (for a finger, before the click). A block
that reads the signal would then move or remove the pressed control and the
click would be lost, so while the main button, a finger or a pen is down on
another element (the press of `docs/runtimeevents.md`) the write of a `change`,
or of a `Debounce` whose delay ends, waits:

- the first handler that runs makes it, and the page and its effects follow
  before the handler's code: the click's handler reads what was typed, and a
  hidden field or a signal an `Effect` keeps from it is up to date. Every
  handler the click had runs, once, also where the block took its button away:
  such a handler has an element that is no longer in the page, so a reference
  to it does nothing and its sizes read 0. A checkbox or radio button of the
  block keeps the choice clicked, unless a signal says otherwise once its
  handlers ran (a handler that refuses it and has the block render);
- a click on a link and a form's submission make it before anything else, so a
  leave guard and a hidden field know what was typed, and so do the end of the
  page and a control bound to the same signal, whose own value comes last;
- else the end of the press makes it, a release beside the control included.

It waits a second at most. A click is still lost when the press is longer than
that, and when a handler runs between the press and the click and the block
moves the control: the field's own `on.Change` or `on.Blur`, an `on.MouseDown`
or `on.PointerDown`, one of a pointer's move or a scroll (`on.PointerMove`,
`on.Scroll`), of a server's event, or a delayed one (`on.Debounce`,
`on.Throttle`) whose time comes. A block that renders for another reason (a
timer, a server's event) waits for no press.

What the visitor typed wins over a `Set` of the same signal made while the
write waits by code no handler starts then: after an `await`, from a live
update, in a timer (`ui.After`). The text lands after it, within the second,
and replaces it. Resetting a form that holds a control of the signal counts as
that control's write: a focused `Lazy` field outside the form is written first,
then shows the reset value.

A changed argument of a shard or a resource sends once the task is over: on one
`change` the binding writes its signal and a handler on the same element, or
on an ancestor, sets another, and the shard they feed sends ONE request with
both values; the page and its effects still update after each listener. Two
timers are two tasks: a field with `Bind(q, Debounce(d))` beside a handler with
`on.Debounce(d)` may send twice. Put the wait on the shard (`ui.Debounce`) and
leave the binding and the handler undelayed. When the
element's part of the page is released (a shard or block rendered again), a
field the update keeps and binds to the same signal (and row, field) keeps
its pending write: it is made when its wait ends, so the new content's
effects see it. A field the update removes, no longer binds or binds
elsewhere (an unkeyed list pairs rows by position) makes it into its own
signal once the update is bound, and shows what it is bound to now; the
text of a keyed binding's removed row is dropped. A
navigation in place makes the focused field's pending write when it begins,
so the leaving page's effects see it. Back, forward and `history.go` make it
first too, for the effects of the state left, but the URL state those effects
set is not written: the entry left keeps its address, and the entry reached
is shown as it was, its field included; a navigation those effects start
(`ui.Go`) is not started and returns false. Also a back or forward that loads
another document makes it before the page goes, so the effects run; a
procedure an effect calls then is an ordinary call, which the browser may
cancel when the page goes (only a leave handler's lasting call outlives it,
`docs/leaving.md`), and without the Navigation API a back or forward to
another document gives the page no event at all: the write is not made.
There a URL-state write still waiting for the entry left is written into it
when the page is hidden, while with the Navigation API it is dropped with the
traversal, as every back or forward drops it: writing it from the traversal's
`navigate` event would be a navigation of its own, which aborts that event.
Only the focused field, or one a press has just left, can hold a pending
write: leaving a field makes it, also where the browser tells no `change`
because the text is again what it was. They apply to text and
number inputs and textareas; a checkbox, radio button or select writes on
one act, and is refused (`a select writes its signal on each choice; Lazy and
Debounce apply to text and number fields`).

## Preventing only sometimes

`on.Prevent` prevents every event that passes the filters. When the handler
decides, it calls `e.PreventDefault()` on its event instead: in a picker,
Enter chooses the highlighted option while the list is open and submits the
form when it is closed.

```templ
<input { on.KeyDown(func(e Event) {
	if open.Get() {
		e.PreventDefault()
		picked.Set(highlighted.Get())
		open.Set(false)
	}
}, on.Keys("enter"))... }/>
```

`on.Keys("enter")` rather than `e.Key() == "Enter"`: it skips the Enter that
confirms an input method's composition, which belongs to the composition and
must not be prevented.

(`examples/handler_options`, `internal/templgen/testdata/golden/preventdefault`.)
The browser handles the event once the handler first waits, so the call
stands in the handler's own body before its first wait, and never in a nested
function literal, which may run later: the rule and what is refused are in
`docs/expressionhandlers.md`, Events. The generator sees the call and registers
the listener not passive (the marker's option `active`, which a template
never writes), so it works for `wheel` and `touchmove` on the window too. It
refuses the options that would keep the call from acting on the event
(`testdata/errors/preventdefault`):

```
on.Prevent cannot stand with e.PreventDefault() in the handler: on.Prevent prevents every event already; keep one of them
on.Passive cannot stand with e.PreventDefault() in the handler: a passive listener cannot prevent the default action
on.Outside cannot stand with e.PreventDefault() in the handler: it would act on an event meant for another element
on.Debounce cannot stand with e.PreventDefault() in the handler: the delayed handler would run after the event was handled
on.Throttle cannot stand with e.PreventDefault() in the handler: the delayed handler would run after the event was handled
```
