# Design

## Context

Handlers are functions of package `on`, generated from the event table in
`internal/templgen/events.go`, spread on an element and rewritten by
`templstack generate` into `ref.OnRef`, which writes the marker
`data-ts-REF="TOKEN e EVENT PAYLOAD"`. The runtime (`browser/bind.js`) adds
the listener to the element under the owner of the element's part of the
page; disposing that owner (navigation in place, a shard rendered again)
removes it. The list `windowEvents` names the events that fire only on the
window or the document; they are refused. See proposal.md for the motivation.

## Goals / Non-Goals

**Goals:** window and document handlers written like element handlers, with
the same lifetime rules, the same token and the same translation of the
handler body.

**Non-Goals:** `beforeunload` and any handler that acts synchronously on the
event object (`preventDefault`); listener options (`passive`, `capture`,
`once`); events of other objects (`navigation`, `screen.orientation`,
`matchMedia`); events outside the HTML standard beyond those already listed.

## Decisions

### 1. A wrapper around the existing functions

`{ on.Window(on.KeyDown(func(e Event) { ... }))... }` and
`{ on.Document(on.VisibilityChange(func() { ... }))... }`, spread on any
element. Go methods cannot take type parameters, so `on.Window.KeyDown` is not
possible, and a second set of 130 functions (`on.WindowKeyDown`) would double
the package for one word. The wrapper takes `templ.Attributer`, the type every
function of `on` returns; the generator checks that its one argument is a call
of a handler function of `on` written inside it, so `on.Window(x)` with a
variable or another marker is refused. `on.Window(on.Event("my-event", fn))`
binds a custom event on the window.

### 2. Generated functions for window and document events

The events of the window and the document get their own table beside the
element table, each with its target, and `on/events_gen.go` gets one function
per entry (`on.PopState`, `on.Online`, `on.VisibilityChange`, ...). Checked
against the HTML Living Standard (index of events, WindowEventHandlers): the
window's are afterprint, beforeprint, beforeunload, hashchange,
languagechange, message, messageerror, offline, online, pagehide,
pagereveal, pageshow, pageswap, popstate, rejectionhandled, storage,
unhandledrejection, unload; the document's DOMContentLoaded,
readystatechange, visibilitychange, and prerenderingchange from Prerendering
Revamped. Nothing was missing from the list; three of its events get no
function (decision 6). blur, focus, load, error and resize also fire on the
window; they stay in the element table and work inside `on.Window`.

The generator refuses:

- a window or document event outside a wrapper, showing the form:
  `{ on.Window(on.PopState(func() { ... }))... }`;
- a window or document event inside the other target's wrapper
  (`visibilitychange` in `on.Window`, `popstate` in `on.Document`), naming the
  right wrapper. `visibilitychange` bubbles from the document to the window,
  so a window listener would run; the rule keeps each event at the target
  the standard fires it at, which is also where its state lives
  (`document.visibilityState`);
- an element event that is known not to reach the wrapper's target. A small
  table lists the element events with a restricted target: resize, blur,
  focus, load and error reach the window only; selectionchange the document
  only; the media events, invalid, toggle, beforetoggle, cancel, close and
  cuechange neither, since they do not bubble. Every other element event,
  `keydown` and `click` among them, is allowed in both wrappers;
- through `on.Event`, inside a wrapper, a standard name (use its function)
  and outside one, a window or document name (use the wrapper).

### 3. Lifetime: the element's part of the page

The listener goes on the window or the document of the element's own
document and is owned by the same owner as an element handler. Disposing the
owner removes it: a navigation in place disposes the page, a shard rendered
again disposes its content, and the new content binds its own listener. No
new mechanism, no hook in the navigation modules. A dispatch already under
way when the owner is disposed does not call the handler (the guard the
element handlers have).

### 4. Protocol: two marker kinds beside `e`

`data-ts-REF="TOKEN w EVENT PAYLOAD"` binds on the window,
`data-ts-REF="TOKEN d EVENT PAYLOAD"` on the document. The marker stays on the
element, carries the token, and keeps the element as the owner's anchor.
Alternatives: a prefix in the event field (`e window:keydown`) would make
`window:keydown` a valid custom event name ambiguous; a separate attribute
would need a second rule for the token. The kinds are pinned in a new shared
table, `browser/testdata/markers.json`: the server's test renders every form
of `rx/ref` and compares the kinds it writes with the table, the runtime's
test compares the kinds it binds. A new file, because the decoders of
`names.json` and `protocol.json` reject unknown keys in packages outside this
change. The forms are `ref.OnWindowRef` and `ref.OnDocumentRef`, with the
arguments of `ref.OnRef`.

### 5. `Event` in a window or document handler

`e.Key()` reads the event, as for elements. `e.Value()` and `e.Checked()`
read the element a handler is on; a window or document handler has none, so
the generator refuses them inside the wrapper. The runtime gives them `""`
and `false` there, for a marker written by hand. Nothing else is added:
what such handlers commonly read (the URL at `popstate`, the key and new value
at `storage`, the visibility state, `navigator.onLine`) needs new methods on
both sides and new rules for the translator; listed as follow-ups.

### 6. Events refused for now

- `beforeunload`: its handler must call `preventDefault` or set
  `returnValue` synchronously, which a handler cannot reach.
- `DOMContentLoaded` and `readystatechange`: they fire while the document
  loads, before or while the runtime binds, and never on a page reached by
  navigation in place, so a handler would run sometimes or never. The
  message says to render the starting state on the server. No function is
  generated: adding one later is compatible, removing one is not.

## Risks / Trade-offs

- [The element table's restricted targets are knowledge that can be wrong]
  → only events whose target the standards state are listed; every other
  event is allowed, which at worst gives a handler that never runs, as
  before for elements.
- [A page event that fired before the bindings started (`pageshow`,
  `pagereveal`, `load` at the first load) does not reach a handler] → the
  documentation says so; navigation in place does not fire them.
- [`unload` is discouraged by browsers] → kept, as the standard has it; the
  documentation points to `pagehide`.

## Migration Plan

None: nothing that generates today changes; the refused message for window
events through `on.Event` now names the form to write.
