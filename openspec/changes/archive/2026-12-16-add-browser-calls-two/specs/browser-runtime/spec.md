## MODIFIED Requirements

### Requirement: Handler options at dispatch
When an event fires, the runtime SHALL first apply the filters of the
handler's options (`self`: the target is the element; `outside`; `keys`;
`notEditable`); an event that fails one SHALL have no other effect. Then
`prevent` SHALL call `preventDefault` and `stop` SHALL call
`stopPropagation`, also for a debounced or throttled handler; `once` SHALL
remove the listener; and the event's snapshot SHALL be taken. `capture` and
`passive` SHALL be options of the listener.

#### Scenario: Prevent only for the filtered key
- **WHEN** an input has a `keydown` handler with `keys:enter` and `prevent`, and the visitor types `a` then Enter
- **THEN** the default action of `a` happens, that of Enter is prevented, and the handler runs once

#### Scenario: Once
- **WHEN** a click handler with `once` is clicked twice
- **THEN** it runs once and the element has no listener left

#### Scenario: Self
- **WHEN** a click handler with `self` is on a backdrop and the visitor clicks a child of the backdrop
- **THEN** the handler does not run

## ADDED Requirements

### Requirement: Typing is left alone
A handler with `notEditable` SHALL not run, and its `prevent` SHALL not
act, when the event's target, the first node of its composed path or else
its `target`, is an `<input>` of a type other than checkbox, radio, button,
submit, reset, range, color, file and image, a `<textarea>`, a `<select>`,
or an element whose `isContentEditable` is true. The members SHALL be read
from the prototypes, so an element named after one cannot change the
answer.

#### Scenario: Space typed in a field
- **WHEN** the window has a `keydown` handler with `prevent,keys:space,notEditable` and the visitor types a space in a text input
- **THEN** the handler does not run and the input gets the space

#### Scenario: Space on the page
- **WHEN** the visitor presses space with the focus on the body
- **THEN** the handler runs and the page does not scroll

#### Scenario: Checkbox
- **WHEN** the visitor presses space on a focused checkbox
- **THEN** the handler runs

### Requirement: The ready event
When the runtime sets `data-templstack="ready"` on the `html` element, it
SHALL dispatch `templstack:ready` on the document, once per document load,
not bubbling and not cancelable. A navigation in place SHALL keep the
attribute and dispatch no second event.

#### Scenario: A script waits for the page
- **WHEN** a module script of the page registers a listener of `templstack:ready` before the runtime has bound the page
- **THEN** the listener runs once, after the handlers are bound

#### Scenario: Navigation in place
- **WHEN** the visitor follows a link in place
- **THEN** no `templstack:ready` is dispatched and the attribute stays `ready`
