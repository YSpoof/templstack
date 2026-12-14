# Design

## Context

A handler is a function of package `on` spread on an element,
`{ on.Click(func() { ... })... }`, rewritten by `templstack generate` into
`ref.OnRef` (`OnWindowRef`, `OnDocumentRef` inside the wrappers of
add-window-events), which writes `data-ts-REF="TOKEN KIND EVENT PAYLOAD"`
with KIND `e`, `w` or `d`. The runtime (`browser/bind.js`) adds one listener
under the owner of the element's part of the page and calls the translated
function with a snapshot of the event. `Bind` writes
`data-ts-model="TOKEN PAYLOAD"`; the runtime writes the signal on `input` and
`change`. See proposal.md for the motivation.

## Goals / Non-Goals

**Goals:** the options people reach for in every framework (Vue's and
Alpine's modifiers, Svelte's `|preventDefault`), checked at generation,
carried in a canonical form both sides pin; debounced and lazy two-way
bindings.

**Non-Goals:** options computed at run time; key options on mouse events
(`ctrl`+click); `on.Window`/`on.Document` handlers that read the element;
handlers that act on the event after an `await` (a debounced handler never
sees its event's `preventDefault` again: it already ran).

## Decisions

### 1. The set: ten options, one type

`on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`, `on.Passive`,
`on.Outside` are variables of type `on.Option`; `on.Debounce(d)`,
`on.Throttle(d)` take a `time.Duration` and `on.Keys(keys...)` constant
strings. Each has a use that otherwise needs JavaScript: `Prevent` a form
submit or a link handled in place; `Stop` a click inside a clickable row;
`Once` a first-interaction setup; `Self` a modal's backdrop (a click on the
backdrop, not on the dialog inside); `Capture` focus or scroll of
descendants, which do not bubble; `Passive` `wheel` and `touchmove` without
blocking scrolling; `Outside` dropdowns and popovers; `Debounce` a search box;
`Throttle` scroll and pointer tracking; `Keys` shortcuts. Rejected: `.left`/
`.right`/`.middle` mouse buttons (rare; a handler can test nothing else
today, follow-up), `.window`/`.document` (the wrappers exist), `.camel` and
`.dot` (custom names are written as they are).

A struct type with an unexported field, not a string type: `on.Option("x")`
does not compile, so the only options are the ones the package offers.

### 2. Options are read by the generator, carried as values

The generator requires every option to be written in the handler's call as
the package's variable or a call of `on.Debounce`, `on.Throttle`, `on.Keys`
with constant arguments, and refuses anything else ("options of a handler
are written in its call, each a constant option of package on"). The option
expressions stay in the generated code, inside `ref.Options(...)`: the
template's `time` import stays used, and the Go values carry the canonical
text the form writes. `on.Option.String` returns it. Rejected: the generator
writing the canonical text into a string argument and dropping the
expressions, which leaves `time` imported and unused.

The generated form with options is one new form,
`ref.HandlerRef(ctx, kind, event, ref, ref.Options(...), handler, captures...)`;
without options the forms stay `OnRef`, `OnWindowRef`, `OnDocumentRef`, so
no generated file changes.

### 3. Durations and keys

A duration is a constant whole number of milliseconds from 1 ms to one hour
(`on.Debounce(300*time.Millisecond)`); the marker writes the number of
milliseconds. Keys are lower-case names from one table: the modifiers
`ctrl`, `alt`, `shift`, `meta`, and exactly one key among `enter`, `escape`,
`tab`, `space`, `backspace`, `delete`, `insert`, `home`, `end`, `pageup`,
`pagedown`, `arrowup`, `arrowdown`, `arrowleft`, `arrowright`, `f1` to
`f12`, `a` to `z`, `0` to `9`. Written in any order, carried in the order
ctrl, alt, shift, meta, key (`keys:ctrl+shift+enter`). A handler with
`on.Keys` runs when the event's key is the key (a letter in either case) and
exactly the listed modifiers are held: `on.Keys("s")` does not run for
`ctrl+s`. A key that belongs to an input method's composition
(`isComposing`, the Enter that confirms a word) never matches. Punctuation is left out: which key gives `?` depends on the
keyboard layout.

### 4. Meaning, in the order the runtime applies it

When the event fires: (1) the filters, `Self` (the event's target is the
element), `Outside` (see 5) and `Keys`; an event that fails one does
nothing else, so `on.Keys("enter"), on.Prevent` prevents only Enter. (2)
`Prevent` calls `preventDefault`, `Stop` calls `stopPropagation`, at once,
also when the handler is debounced or throttled: the browser's default
action cannot wait. (3) `Once` removes the listener. (4) The snapshot of the
event is taken. (5) `Debounce(d)` runs the handler `d` after the last event,
with the last event's snapshot (trailing). `Throttle(d)` runs it at once,
then at most once per `d`; an event inside the window makes one more run at
its end with the latest snapshot (leading and trailing). Pending runs are
dropped when the element's part of the page is released. `Capture` and
`Passive` are options of `addEventListener`; `Prevent` asks for
`passive: false`, since browsers make `wheel` and touch listeners of the
window, the document and the body passive by default.

### 5. Outside

`on.Click(close, on.Outside)` listens on the element's document in the
capture phase, so a `Stop` elsewhere cannot hide the click, and runs when the
event does not come from the element or inside it (`composedPath()`, which
sees through shadow roots, or the target), while the element is in the
document and shown (`checkVisibility()`): a closed dropdown that is hidden
does not react. A click whose `pointerdown` was inside the element (a text
selection dragged out of a field) is not a click outside. Every element event passes the document in the capture
phase, also one that does not bubble (`focus`, `play`), so `Outside` takes
any element event.

### 6. Combinations refused

Both sides: `Passive` with `Prevent` (a passive listener cannot prevent);
`Debounce` with `Throttle`; `Outside` with `Prevent`, `Stop` (they would act
on a click meant for another element), `Self` or `Capture` (it sets its own
phase); `Self` and `Outside` inside `on.Window` or `on.Document`, which have
no element to compare with. The generator only: `Keys` on an event other
than `keydown`, `keyup` and `keypress`; an option twice. With `Capture` or
`Outside` a handler listens in the capture phase, which every element event
passes on the window and the document: the wrappers then accept the events
that do not bubble (`on.Document(on.Focus(f, on.Capture))`).

### 7. Protocol

Handler: the event field becomes `EVENT/OPTIONS`; an event name cannot hold
`/` (`render.ValidEventName`), so the split is unambiguous. OPTIONS is the
options in the table order prevent, stop, once, self, capture, passive,
outside, debounce, throttle, keys, comma-separated, each `name` or
`name:argument`: `e keydown/prevent,keys:ctrl+s [..]`. Model: a third part
after the payload, `[SIGNAL] debounce:300` or `[SIGNAL] lazy`; the payload
always ends with `]` and an option never holds `]` or a space. The runtime
checks the whole text against the grammar and the combinations, in the
canonical order only, and skips the binding with a console error otherwise.
The rules are `internal/render/options.go` and `browser/options.js`, pinned
by the new keys `handlerOptions` and `modelOptions` of
`browser/testdata/markers.json` (cases "KIND OPTIONS" and "OPTIONS").

### 8. Bind options in package rx

`Bind(q, Debounce(300*time.Millisecond))` and `Bind(q, Lazy)`, of type
`rx.BindOption`: three names, the fewest that read well beside `Bind`
(`BindDebounce` was rejected as a stutter). They apply to text inputs,
textareas, number and range inputs; on a checkbox, a radio button or a
select a change is one act, so there is nothing to wait for: the generator
refuses them on `<select>` (it does not see an input's type) and the
runtime skips such a binding. One option per binding: `Lazy` with
`Debounce` is refused. `ref.BindRef` takes them variadically, so Go code
that calls it by hand passes them too; they are checked at render.

Meaning: the field always shows what the visitor types; only the write to
the signal waits. `Debounce(d)` writes `d` after the last `input`, and at
once on `change`. `Lazy` writes on `change` only. A pending write is flushed
before any handler of the same element runs (a `keydown` Enter handler reads
the typed text), before any handler at all while the field has the focus (a
ctrl+s shortcut on the window saves what was typed) and, in the capture phase of the field's form's `submit`,
before every submit handler. When the element's part of the page is
released, a pending write is made while the element is still in the page
and dropped otherwise: a shard rendered again disposes its content before
the morph keeps the field, and dropping the write would let the new binding
show the old value over what was typed.

### 9. Browser modules

`browser/bind.js` is near 600 lines. Its handler section moves to
`browser/handlers.js` and its two-way bindings to `browser/model.js`; the
option grammar is `browser/options.js`. `bind.js` re-exports
`reportFailure`, which `runtime.js` imports, so no off-limits file changes.

## Risks / Trade-offs

- [Exported option variables can be reassigned by Go code] → the generator
  reads them by name; the run-time value would differ only for code that
  assigns to `on.Prevent`, which nothing should; documented.
- [`Outside` with a toggle button outside the dropdown closes and reopens
  it] → documented: spread `Outside` on an element that holds both.
- [`Keys` follows `KeyboardEvent.key`, which depends on the layout] → only
  layout-stable names and letters; `code` was rejected because `Keys("a")`
  would then mean the key labelled Q on AZERTY.

## Open Questions

- Mouse buttons and modifier keys on mouse events (`ctrl`+click). Recommend a
  later change with `on.Button("middle")` and `on.Keys` allowed on mouse
  events.
- Whether `Debounce` should also flush on `blur`. Recommended no: `change`
  fires on blur after an edit, which already flushes.

## Migration Plan

None: handlers without options generate the same code and markers.
