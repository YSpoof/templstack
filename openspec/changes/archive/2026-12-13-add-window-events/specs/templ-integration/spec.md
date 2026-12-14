# Spec Delta

## ADDED Requirements

### Requirement: Window and document handlers
`on.Window(h)` and `on.Document(h)` SHALL bind the handler `h`, a call of a
handler function of package `on` written inside the wrapper, to the window or
the document of the page, when the wrapper is spread directly on an element.
`on.Window(on.Event(name, fn))` and `on.Document(on.Event(name, fn))` SHALL
bind a custom event by its name. A wrapper whose argument is not such a call
SHALL be an error that shows the form to write.

#### Scenario: Key on the window
- **WHEN** a template writes `<div { on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }></div>` and the visitor presses `Escape` with the focus anywhere on the page
- **THEN** `last` holds `Escape`

#### Scenario: Document event
- **WHEN** a template writes `<p { on.Document(on.VisibilityChange(func() { hidden.Set(hidden.Get() + 1) }))... }></p>` and the page is hidden
- **THEN** the handler runs once

#### Scenario: Custom event on the window
- **WHEN** a template writes `{ on.Window(on.Event("app:refresh", func() { ... }))... }` and a script dispatches `app:refresh` on the window
- **THEN** the handler runs

#### Scenario: Wrapper around a variable
- **WHEN** a template writes `{ on.Window(h)... }` where `h` holds a handler
- **THEN** generation fails at the argument, showing `on.Window(on.KeyDown(func(e Event) { ... }))`

### Requirement: Window and document events stay at their target
A function of a window or document event SHALL be an error outside a wrapper,
with a message that shows the wrapper to write, and inside the wrapper of the
other target, naming the right one.

#### Scenario: Window event on an element
- **WHEN** a template writes `<p { on.PopState(func() { ... })... }></p>`
- **THEN** generation fails, showing `{ on.Window(on.PopState(func() { ... }))... }`

#### Scenario: Document event on the window
- **WHEN** a template writes `{ on.Window(on.VisibilityChange(func() { ... }))... }`
- **THEN** generation fails, naming `on.Document`

### Requirement: Element events inside a wrapper
An element event SHALL be allowed inside both wrappers unless it is known
not to reach the wrapper's target: `resize`, `blur`, `focus`, `load` and
`error` reach the window only, `selectionchange` the document only, and the
media events, `invalid`, `toggle`, `beforetoggle`, `cancel`, `close` and
`cuechange` neither.

#### Scenario: Resize on the document
- **WHEN** a template writes `{ on.Document(on.Resize(func() { ... }))... }`
- **THEN** generation fails, naming `on.Window`

#### Scenario: Element event that never reaches the window
- **WHEN** a template writes `{ on.Window(on.Play(func() { ... }))... }`
- **THEN** generation fails, saying `play` fires only on elements

#### Scenario: Bubbling element event
- **WHEN** a template writes `{ on.Document(on.Click(func() { ... }))... }`
- **THEN** generation succeeds and the handler runs for a click anywhere in the document

### Requirement: Events without a handler form
`beforeunload`, `DOMContentLoaded` and `readystatechange` SHALL have no
function in package `on` and SHALL be refused through `on.Event`, inside or
outside a wrapper, with a message that says why: a `beforeunload` handler
must act synchronously on the event object, and the other two fire while the
document loads, before handlers are bound, and never after navigation in
place.

#### Scenario: beforeunload
- **WHEN** a template writes `{ on.Window(on.Event("beforeunload", func() { ... }))... }`
- **THEN** generation fails, saying a `beforeunload` handler must act synchronously on the event

#### Scenario: DOMContentLoaded
- **WHEN** a template writes `{ on.Document(on.Event("DOMContentLoaded", func() { ... }))... }`
- **THEN** generation fails, saying the event fires before handlers are bound

## MODIFIED Requirements

### Requirement: One function per standard event
Package `on` SHALL have one function per standard element event, generated
from one list that follows the HTML standard's global event handlers
(including `command`), and one function per event that fires only on the
window or the document (the HTML standard's window event handlers, the
document's `visibilitychange`, and `prerenderingchange`), generated from a
second list that records each event's target, except for the events without
a handler form.

#### Scenario: Misspelled event
- **WHEN** a template writes `{ on.Clik(func() { ... })... }`
- **THEN** the Go compiler and the editor report `on.Clik` as undefined

#### Scenario: Window-only event
- **WHEN** a template looks for `on.PopState`
- **THEN** the function exists and binds `popstate` inside `on.Window`

#### Scenario: Event without a handler form
- **WHEN** a template looks for `on.BeforeUnload` or `on.DOMContentLoaded`
- **THEN** no such function exists

### Requirement: Custom events
`on.Event(name, fn)` SHALL bind a custom event. A name holding `-`, `:`, `.`
or an upper-case letter SHALL be bound as written. An unknown all-lower-case
name SHALL be bound as written with a warning. A name within two edits of a
standard event SHALL be an error with the suggestion. A standard name in any
case SHALL be an error naming the function to use; outside a wrapper, a
window or document event SHALL be an error that shows the wrapper to write.

#### Scenario: Custom event
- **WHEN** a template writes `{ on.Event("item-added", func() { ... })... }`
- **THEN** generation succeeds and the handler runs when an `item-added` event fires on the element

#### Scenario: Unknown lower-case name
- **WHEN** a template writes `{ on.Event("zzzzzz", func() { ... })... }`
- **THEN** generation succeeds with a warning that the event is not known and is bound as written

#### Scenario: Misspelled standard name
- **WHEN** a template writes `{ on.Event("clcik", func() { ... })... }`
- **THEN** generation fails at the name with `did you mean on.Click?`

#### Scenario: Standard name through Event
- **WHEN** a template writes `{ on.Event("click", func() { ... })... }`
- **THEN** generation fails at the name, naming `on.Click`

#### Scenario: Window event through Event
- **WHEN** a template writes `{ on.Event("popstate", func() { ... })... }`
- **THEN** generation fails at the name, saying `popstate` fires on the window and showing `on.Window(on.PopState(...))`

#### Scenario: Window event through Event inside the wrapper
- **WHEN** a template writes `{ on.Window(on.Event("popstate", func() { ... }))... }`
- **THEN** generation fails at the name, naming `on.PopState`
