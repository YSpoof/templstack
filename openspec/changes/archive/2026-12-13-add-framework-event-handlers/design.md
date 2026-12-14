# Design

## Decisions taken

The owner chose (b), two typed triggers, `on.Flash(func(f on.FlashMessage) { ... })`
and `on.Failure(func(f on.RequestFailure) { ... })`, and the names and package
of U2.

The same toast, in each candidate form (`toasts` is a `Signal[[]Toast]`,
`pushed` a package function, decision 9):

- (a) `<ol { on.Document(on.Event("templstack:flash", func(e Event) { toasts.Set(pushed(toasts.Get(), Toast{Kind: e.FlashKind(), Text: e.FlashText(), Left: 5})) }))... }>`
- (b) `<ol { on.Flash(func(f on.FlashMessage) { toasts.Set(pushed(toasts.Get(), Toast{Kind: f.Kind, Text: f.Text, Left: 5})) })... }>`
- (c) `{{ last := ui.LastFlash(ctx) }}` and `@Effect(last.Get(), func(f ui.FlashValue) { toasts.Set(pushed(toasts.Get(), Toast{Kind: f.Kind, Text: f.Text, Left: 5})) })` (two equal flashes in a row are one value: the second shows nothing)

### U1. The form: dedicated triggers (chosen), `on.Event` with typed readers, or reactive reads

Chosen, and written into the specs and tasks: **(b) two triggers in
package `on`**, `on.Flash` and `on.Failure`, spread on any element.

- Type-safe and discoverable: a typo is a compile error, the value is a
  struct whose fields the handler reads (`f.Text`, `f.Status`), and the
  godoc of package `on` lists both next to `on.Leave`.
- Smallest change: both are triggers, so the generator reuses the trigger
  path (`internal/templgen/triggers.go`: no options, refused in wrappers,
  `TriggerRef`). The translator already translates a root literal with one
  struct parameter, as it does `on.SizeChange`'s two ints; it needs only the
  handler rule of decision 5.
- The `templstack:` prefix stays reserved: nothing about application events
  changes, and `Dispatch("templstack:flash")` stays refused.

Refused: **(a) `on.Event("templstack:flash", ...)` under `on.Document` with
typed readers on `rx.Event`**. The name is a string whose typo binds
silently; `rx.Event` would grow readers that mean nothing for every other
event and keep methods (`Value`, `PreventDefault`, `Detail`) that do not
apply here; the handler options would need a rule per framework event; and
a handler bound to a DOM event inherits every hole of decision 3.

Refused: **(c) reactive reads, `ui.LastFlash()` or a signal `rx.Flashes`**.
A flash is an occurrence, not a state: equal flashes in a row are one value,
and a signal of an equal value wakes nobody. A list held by the runtime needs
a lifetime across navigations and a size limit, and the template still needs
a handler to remove an entry. It adds a page-wide runtime value that
templates read, a new kind of state.

### U2. Names and package of the values

Chosen: `on.FlashMessage { Kind, Text string }` and
`on.RequestFailure { Kind, Name string; Status int; Reason string }`, in
package `on`. Templates import `rx` with a dot, so each name added to `rx`
can collide with a name of the application's package (`templ Flash()` is a
likely component); `on` is imported by name, as `on.Handler` already is for
that reason (`on/on.go`). Refused: `rx.Flash` and `rx.Failure` (collision,
and a change of the pinned list in `rx/exported_test.go`); `ui.FlashMessage`
(`ui` holds server functions). Other names if preferred: `on.Flashed` /
`on.Failed`.

## Context

The runtime dispatches five events on `document` through `announce` in
`browser/appEvents.js`; the detail is a plain object, created per dispatch
(`announceFailure`, `announceFlash`). A handler reads only a text detail
(`eventView` in `browser/handlers.js`). `on.Event("templstack:flash", ...)`
passes the generator today: `customEventProblem`
(`internal/templgen/events.go`) falls through for a name holding `:`. Its
handler gets `e.Detail() == ""`.

Triggers are markers `t NAME[/OPTIONS]` bound by `browser/triggers.js` under
the element's owner; `bindTrigger` calls `handler(...args, run)`, and passes
an event view only when there are no arguments. `browser/bind.js` gives the
`leave` trigger an owner of its own (`lastingOwner`), which
`browser/procedure.js` reads for that handler's calls. A procedure's flash is
announced inside `try`, before `finally` ends the call's count and policy
turn; its failure is announced in `finally`, after them
(`browser/procedure.js` near lines 280-300). A form's flash (422, stay) is
announced after `Pending()` ended (`browser/form.js`).

## Goals / Non-Goals

**Goals:** the flash of an answer in place and a failed request reach Go code
in a template, typed and untouchable by scripts; a toast stack with no
script; no loop between these handlers and the calls they make.

**Non-Goals:** handlers for `navigate`, `leave` and `shard`; client-side list
rendering (a follow-up, proposal); changing what the events carry for
scripts; loosening the name rule of application events.

## Decisions

### 1. Triggers `flash` and `failure`

`on.Flash(handler func(FlashMessage), options ...Option)` and
`on.Failure(handler func(RequestFailure), options ...Option)` in
`on/triggers.go`. `options` exists only so the generator can name an option
at its place, as for `on.Leave`. Markers `t flash` and `t failure`, no option
words (`internal/render/options.go`, `browser/options.js`,
`browser/testdata/markers.json`). Inside `on.Window` or `on.Document` both
are refused with a message of their own: they need no wrapper.

### 2. Which events

- `flash`, `error`: asked for; added.
- `leave`: `on.Leave` runs at that moment with the page's state; a handler
  of the event would add only the destination URL.
- `shard`: "run once when content appears" is `on.Mount` (coming); the
  event's `elements` serve scripts.
- `navigate`: the new page binds its own handlers, and URL state is
  reactive; the event would add only the driver name.

Nothing prevents them later: another trigger with a value struct in `on`.

### 3. Handlers never listen to the DOM

A listener on `document` cannot be trusted: a script can keep the runtime's
event object and dispatch it again; a script listener bound earlier runs
first and can change `e.detail` (a plain object) or stop propagation; and
the order between listeners is the order they were added.

So the triggers do not listen. `appEvents.js` keeps a module-private
registry per document (`WeakMap` document → flash entries, failure entries).
A `flash` or `failure` trigger adds an entry for its handler and removes it
when its owner is disposed. `announceFlash` and `announceFailure`:

1. read the values from their own arguments into a frozen record;
2. dispatch the DOM event exactly as today (name, plain detail, not
   bubbling, not cancelable);
3. take the entries registered now (a copy of the list), and call each whose
   owner is still alive, in registration order, with a fresh unfrozen copy
   (`{ Kind, Text }` or `{ Kind, Name, Status: BigInt(status), Reason }`),
   through `withRun` and `reportFailure` as `bindTrigger` does.

Handlers after the DOM dispatch, because the scripts' timing stays exactly
as it is today, and the handlers' place is fixed: after every script
listener, whatever the order of `addEventListener`. Before was possible too,
but would have moved new code ahead of existing listeners. A fresh copy per
handler, because translated code may assign a field of its parameter
(`f.Text = "x"`); a frozen value would throw there, a shared one would leak
to the next handler.

What a handler may trust: its value came from the runtime, a flash that
passed `flashOf` (kind `[a-z0-9-]{1,32}`, text 1 to 1024 bytes) or a failure
of one of the page's requests. The text is still data: a binding shows it
escaped. The "malformed detail" check of the first draft is gone: the values
never pass through the detail.

### 4. One order for flash and failure: after the bookkeeping

Today a procedure's flash and application events are dispatched inside
`try`, while the call still counts as pending and its policy turn is open.
They move to `finally`, after `turn.end()`, the count and `done()`, beside
`announceFailure`: on success, flash first, then the application events,
then the code that awaits the call resumes (the promise settles after
`finally`). One rule then holds for every announcement: after the request's
bookkeeping. Forms already follow it.

What changes for scripts: a listener of a procedure's `templstack:flash` or
of its emitted events now reads `Pending()` false and may call a `drop`
procedure again, as a listener of `templstack:error` already may. The order
flash, then application events, then the awaiting code is unchanged. Refused:
documenting the procedure flash as the exception: a handler that disables a
button while `save.Pending()` would read the wrong state in the flash
handler only.

### 5. What the handler may contain

Any handler statement: signals, procedure calls, streams, `ui.Go`, and
`Reset` and `Cancel` of a form. Today `isHandler`
(`internal/transpile/dispatch.go`) accepts only no parameter or one
`rx.Event`, so `form.go` would refuse `Reset` ("belongs in a handler"). The
signature cannot decide alone: an `Effect` function over a
`Signal[on.FlashMessage]` has the same type. So the generator tells the
translator that the root literal is the function of `on.Flash` or
`on.Failure` (an option of the translator's entry point, set by
`internal/templgen/triggers.go`); `isHandler` is true for it.

`Dispatch` stays refused, with "rx.Dispatch needs the event of an element;
on.Flash and on.Failure have none": a trigger with arguments gets no event
view (`browser/triggers.js`, `bindTrigger`), and any element that needs the
flash binds `on.Flash` itself. An `rx.Event` parameter is a type error.

### 6. No loops: calls made by these handlers are quiet

Rule: a flash or failure caused by a procedure call or stream read that a
flash or failure handler made runs no flash or failure handler. Scripts still
get the event; `Failed()` is still set.

How: `bind.js` gives `flash` and `failure` triggers a child owner marked in a
module-private set (as `lastingOwner` marks leave handlers); the handler's
calls carry that owner across awaits. `procedure.js` passes the call's owner
to `announceFlash` and `announceFailure`, which skip the handler registry
(not the DOM dispatch) for a marked owner.

Why a rule: the natural code loops. A failure handler that reports the
failure (`logError.Call(...)`) loops at network speed while the server is
unreachable; a flash handler whose call answers with a flash loops on every
answer. One rule for both kinds also stops the cross loop. Refused: a
documented caution alone; a re-entrance guard per handler (drops unrelated
failures that arrive while it awaits); a depth counter or a time window
(arbitrary, still loops up to the limit). A retry from a failure handler
stays possible: it is sent once, and its failure does not retry again.

Not covered, named in the docs with a scenario each (client-reactivity,
Requests a handler causes without calling them):

- (a) A handler's signal write wakes an `Effect` that calls a procedure that
  fails. The effect's owner is not marked. Marking would need the write's
  origin carried through the batch into the effect run, for a chain the
  author wrote on purpose in two places.
- (b) A handler's call answers with a refresh, and that shard's request
  fails (`browser/runtime.js` announces it without an owner). Carrying a
  mark on the refresh would touch shard requests, which merge several
  causes into one request.

Neither occurs in the toast example (no effect, no shard), and each needs a
failing server function on both sides of the loop. Naming them costs
nothing; the machinery would touch the batch and the shard request.

### 7. Where the handler lives

On a layout element it exists on every page. A navigation in place releases
the old page's part, which removes its registry entries, before the new page
binds its own: one handler per announcement. Calls of a released part
announce no failure already (No error event without a failure). Several
handlers each run, in registration order. A handler in a shard that renders
again leaves with the old content and is registered again from the new one.
A flash answered with a shard refresh reaches the content registered when it
is announced.

Kept elements (`browser/keepPage.js`, `keep.js`): a whole kept element
(`Keep()`) is never bound, its subtree neither (browser-runtime, A kept
element is not bound), so a handler there is never registered on any page,
reported once in development mode: it cannot double, and there is nothing to
die. An element kept by attributes (`Keep("class")`) follows the new render:
its markers are bound from the destination under the new page's owner, and
the old entry left with the old owner: one handler.

### 8. Framework names through `on.Event`

`on.Event("templstack:...")` binds silently today; the application event
name rule applies to `Dispatch` and to emitted names, not to listening. So a
warning loosens nothing. `customEventProblem` gains warnings, never errors,
for names starting with `templstack:`: outside `on.Document` (on an element
or in `on.Window`) the event never arrives, since the runtime dispatches on
the document without bubbling; `flash` and `error` name `on.Flash` and
`on.Failure`; an unknown name lists the five. The generated code does not
change.

### 9. The example: a toast stack with no script

`examples/toasts`. The stack lives in the layout.

```go
// toasts.go
type Toast struct {
	Kind, Text string
	Left       int // seconds it still shows
}

const maxToasts = 3

// firstToasts is the stack a render starts with: the flash of a redirect.
// It runs on the server only.
func firstToasts(kind, text string) []Toast {
	if text == "" {
		return nil
	}
	return []Toast{{Kind: kind, Text: text, Left: 5}}
}

func pushed(ts []Toast, t Toast) []Toast {
	out := rx.Append(ts, t)
	if len(out) > maxToasts {
		return rx.Without(out, 0)
	}
	return out
}

func ticked(ts []Toast) []Toast {
	var kept []Toast
	for _, t := range ts {
		if t.Left > 1 {
			kept = rx.Append(kept, Toast{Kind: t.Kind, Text: t.Text, Left: t.Left - 1})
		}
	}
	return kept
}

func at(ts []Toast, i int) Toast {
	if i < len(ts) {
		return ts[i]
	}
	return Toast{}
}
```

```templ
templ Toasts() {
	{{ kind, text := ui.Flashed(ctx) }}
	{{ toasts := State(ctx, firstToasts(kind, text)) }}
	<ol class="toasts" aria-live="polite"
		{ on.Flash(func(f on.FlashMessage) { toasts.Set(pushed(toasts.Get(), Toast{Kind: f.Kind, Text: f.Text, Left: 5})) })... }
		{ on.Failure(func(on.RequestFailure) { toasts.Set(pushed(toasts.Get(), Toast{Kind: "error", Text: "Something went wrong. Try again.", Left: 8})) })... }
		{ on.Interval(time.Second, func() { toasts.Set(ticked(toasts.Get())) })... }>
		for i := range maxToasts {
			<li hidden?={ len(toasts.Get()) <= i } { Attr("data-kind", at(toasts.Get(), i).Kind)... }>
				{ at(toasts.Get(), i).Text }
				<button type="button" aria-label="Close" { on.Click(func() { toasts.Set(Without(toasts.Get(), i)) })... }>×</button>
			</li>
		}
	</ol>
}
```

- A flash after a redirect: rendered from `ui.Flashed` as the first state.
  The runtime announces no flash for a page it loads.
- A flash on an answer that does not navigate: added by `on.Flash`.
- A failed call: `on.Failure` adds the generic message.
- Removal: by a click (`Without`), and by one `on.Interval` of a second that
  counts each toast down.

Checked against the code and tests: a package function may declare
`var s []T`, loop with `for _, v := range` and call `rx.Append` and
`rx.Without` (`rx/collection.go`; `internal/transpile/testdata/api/funcs.go`
`orderTotal`, `composite.go` `zeroComposite`, `appendSignal`), and reads
package constants. Slices compare by content, so an equal `Set` wakes
nobody: an empty stack costs one small call per second. The translator's
vocabulary (`docs/expressions.md`) has no `time` function: no clock.

What the language lacks, worked around inside what exists:

- No list that grows in the browser: `for` renders once on the server, so
  the stack renders `maxToasts` fixed slots shown with `hidden?=`. On
  removal the later texts shift up a slot and `aria-live` reads them again.
  A shard would cost a request per change, and its failure feeds the
  failure handler (decision 6, not covered).
- No clock: each toast counts seconds down instead of holding an expiry.
- No one-shot timer: `on.Interval` is per element with a constant period.

### 10. The existing examples

- `examples/forms`: `flash.js` fills one `<p class="toast">` from
  `templstack:flash`. It becomes
  `{{ toast := State(ctx, on.FlashMessage{}) }}` and
  `<p class="toast" role="status" hidden?={ toast.Get().Text == "" } { Attr("data-kind", toast.Get().Kind)... } { on.Flash(func(f on.FlashMessage) { toast.Set(f) })... }>{ toast.Get().Text }</p>`,
  its CSS keyed on `data-kind`. Its end-to-end driver keeps listening to
  `templstack:flash` for the order checks: the DOM event stays.
- `examples/runtimeevents`: `events.js` sets up shard content on
  `templstack:shard` and `templstack:navigate` and shows one message on
  `templstack:error`. It stays the example of the events for scripts.

## Risks / Trade-offs

- [Procedure flash and emitted events move after the bookkeeping] → A
  listener reading `Pending()` now reads false. Node tests that pinned the
  old moment change with it; `docs/reference.md` and `docs/server.md` say
  it.
- [The stack keeps only `maxToasts` toasts, text shifts on removal] →
  Follow-up: client-side list rendering.
- [A retry from a failure handler is tried once] → Documented effect of the
  rule.
- [Effect chains and shard refreshes can still loop] → Named in the docs
  with a scenario each (decision 6).
- [Toasts shown before a navigation in place are gone after it] → Each page
  starts from its own render, as all page state does.

## Migration Plan

Additive, except the order of decision 4, which is listed in the proposal.
