# Design

## Context

Handlers receive an event view built by `eventView` in `browser/bind.js`:
`value()`, `checked()` and `key()`, read when the event fires. `on.Event`
binds a custom event by name; `customEventProblem` in
`internal/templgen/events.go` refuses standard names and warns on unknown
lower-case ones. A procedure's answer is `[TYPE, value]` with status 200, or a
204 with `X-Templstack-Redirect` (`add-redirects`). `ui.Go` is translated to a
helper call of `$` (`browser/expr.js`); translated code reaches nothing but
`$` and its captures.

## Goals / Non-Goals

**Goals:** a handler and a procedure can each send an event with one text;
a handler reads the text; a server answer can never make the browser
dispatch an event the browser or the framework would take for its own; bounded
size; the same rule in Go and JavaScript.

**Non-Goals:** typed details, events from shard requests, cancelable
events, events that cross into other documents.

## Decisions

### 1. `Dispatch` in `rx`, `Emit` on `*ui.Cx`

```go
func Dispatch(name string, detail ...string) // rx; browser only
func (cx *Cx) Emit(name string, detail ...string) // ui
func (e Event) Detail() string // rx
```

`rx` is the vocabulary templates import with a dot, so a handler reads
`Dispatch("todo:saved", t.Title)`, as it reads `Append` or `If`. `Emit`
belongs to the procedure's context, beside `cx.Redirect`. The detail is
variadic so that the frequent case without one stays short; more than one
detail is refused (generation for `Dispatch`, a 500 for `Emit`).

Alternatives rejected: `ui.Dispatch` (templates would need a second import
for a template feature); a typed detail (`Event` is not generic and Go has no
generic methods, so `e.Detail()` could not return the sender's type; a
`Detail[T](e)` function would need a type check at run time on both sides).

### 2. The detail is one text

`e.Detail()` returns the event's `detail` when it is a string and the empty
string otherwise: for events without one, for standard events, and for a
custom event another script dispatched with an object, a number or `null`.
No object reaches translated code. The text is data: a handler that shows it
goes through the usual text binding, which escapes it; no form of the
framework inserts it as markup.

`Dispatch` and `Emit` without a detail send the empty string, so plain
JavaScript listeners always find a string in `event.detail`.

Limit: 256 bytes of UTF-8 for a detail that `Dispatch` or `Emit` sends.
Reason: a notice, an id or a short message fits; a larger payload belongs in
a procedure's result. A detail read from another script's event is not cut:
that is the page's own code.

### 3. The application event name rule

A name that `Dispatch` and `Emit` accept: a valid event name of the marker
rule (`render.ValidEventName`: visible ASCII without `"'<>/=&` and the
backtick), at most 64 bytes, holding at least one of `-`, `:` and `.`, and not starting
with `templstack:` in any case.

Reason: every event of a browser specification is letters only, so no
application event can be taken for one, whatever its case
(`click`, `Click`, `DOMContentLoaded`), and the browser checks the rule
without a list of standard events that would drift from the server's. The
prefix `templstack:` is the framework's own (`templstack:navigate`, which the
runtime dispatches on the document): a name built from data in `cx.Emit`, or
a `Dispatch` that bubbles to the document, must not forge it. Events of other
libraries are not covered (`sl-change` passes).
`on.Event` binds such names without a warning. Names such as `toast` or
`myEvent`, which `on.Event` binds with a warning or as written, are refused
here: write `app:toast`, `todo:saved` (open question 1).

`render.ValidAppEvent` holds the Go rule, `isAppEvent` in
`browser/appEvents.js` the JavaScript one; `eventNames` in
`browser/testdata/procedures.json` pins both.

### 4. `Dispatch` in the browser

`Dispatch` is translated only in a handler: a root function literal with no
parameter or one `rx.Event` parameter. In an `Effect` function, a reactive
value or anywhere else it is refused ("dispatching outside a handler"); an
effect has no element. Its name must be a constant that passes the rule,
checked at generation.

Translation: `$.dispatch(EV, "todo:saved", detail)`, where `EV` is the
handler's event parameter, or a parameter the translator adds when the
handler declares none (the runtime passes the event view to every handler).
The event view carries `target`, the element the handler is on, or for a
handler bound with `on.Window` or `on.Document` the window or the document
(the listener's `currentTarget`, read when the event fires, since it is
`null` afterwards).

The event: `CustomEvent(name, { bubbles: true, detail })`, not cancelable,
not composed, dispatched synchronously, so listeners have run when the next
statement of the handler runs. A detail over the limit throws: the handler
fails at the call and the failure is reported. On the server `Dispatch`
panics with a message naming it.

### 5. `Emit` on the wire: one header

`X-Templstack-Emit: [["app:toast","saved"],["cart:changed",""]]`: a JSON array
of `[name, detail]` pairs, in the order of the `Emit` calls. Every character
outside printable ASCII is escaped as `\uXXXX`, since a header carries bytes;
a detail that is not valid UTF-8 has each invalid sequence replaced by
U+FFFD, as results do.

Limits per answer: 8 events, 256 bytes of detail each, 4096 bytes of header
value. A name the rule refuses, a second detail, or an answer over a limit
makes the call fail with a 500, logged with the procedure, the name and the
broken limit, never the detail: a bug of the application, which a silent
drop would hide. A panic gives a 500 without the header.

The header is written on the 200 answer and on the 204 redirect answer.
Reason: a header works for both, and for a stream before its first value; a
field beside the result would not exist in a redirect.

Alternative rejected: a field in the result's body (no body on a redirect);
one header line per event (`Headers.get` joins lines with ", ", which a
detail may hold).

### 6. Order in the browser

- 200: the events are dispatched on the page's window after the result
  decoded and before the call resolves, so the listeners have run when the
  handler resumes.
- 204 redirect: after the destination is shown in place, so the new page's
  window listeners receive them ("signed in"). The runtime knows it by the
  release of the caller's page part, which only showing a destination in
  place does. When the destination loads as a document, the route is
  refused or the navigation is aborted, they are lost: the old page's
  handlers never receive them.
- Any other status, a dropped, replaced or released call: none.

### 7. The browser checks the header

The runtime reads the header only on 200 and 204 answers of the call
endpoint and accepts it only when it is at most 4096 characters, valid JSON,
an array of at most 8 pairs of strings, each name passing the rule and each
detail at most 256 bytes. Anything else: one console error, no event
dispatched, the call's result still delivered.

### 8. Where the code goes

`rx/dispatch.go`, `ui/emit.go`, `internal/render/appevent.go` (rule, limits,
header encoding), `internal/transpile/dispatch.go`, `browser/appEvents.js`
(rule, header parser, `dispatch`, `emitOn`). Shared files change in single
places: `serveCall` calls `writeEmits` once before the answer; `eventView`
gains `detail` and `target`; `request` in `wire.js` returns the parsed events;
`sharedProcedure` dispatches them; `start` puts the page's window on the
context; `expr.js` re-exports `dispatch`.

## Risks / Trade-offs

- [Script listeners] A listener of another script receives the events and
  their text. → They are the page's own scripts; the text is the
  application's own, chosen to be shown.
- [Header size behind proxies] Some proxies cap header sizes near 8 KiB. →
  The header value is capped at 4096 bytes.
- [Lost events on a document load] A redirect to a page outside the page
  list loses the events. → Documented.

## Migration Plan

Additive. Nothing to regenerate.

## Open Questions

1. **Name rule.** Recommendation: as built, a `-`, `:` or `.` is required.
   Allowing camelCase names (`toastShown`) needs the standard event list in
   the browser and a rule for names such as `DOMContentLoaded`.
2. **Events from shard requests.** Recommendation: later, with the same
   header, once `add-pending-state` has landed in the shard request code.
3. **Detail limit.** Recommendation: 256 bytes; raise it when an
   application needs more, the header cap stays 4096 bytes.
