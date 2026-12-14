# Spec Delta

## ADDED Requirements

### Requirement: Computed values are consistent
When signals change, every binding SHALL see derived values computed from the
new signal values; no binding SHALL be updated from a mix of old and new
values. A derived value SHALL be computed before the bindings that read it in
the same update.

#### Scenario: Value and its double
- **WHEN** a text shows `a.Get() + double.Get()`, with `double` derived as `a.Get() * 2`, and `a` changes from `1` to `2`
- **THEN** the text changes from `3` to `6` and never shows another value

### Requirement: Effects run after the page is updated
The functions of effects SHALL run after the bindings of the same update
have been applied to the document: bindings first, then the effects'
functions in document order. Signals an effect's function sets SHALL lead to
a further round of updates.

#### Scenario: Effect sees the new document
- **WHEN** a signal change updates a reactive text and triggers an effect whose function reads that text from the document
- **THEN** the function reads the new text

### Requirement: Effects are limited and isolated
An effect that keeps triggering itself SHALL be stopped by the same run limit
as bindings and reported in the console. An effect's function that throws or
whose procedure call fails SHALL be reported in the console, SHALL NOT stop
other bindings or effects, and SHALL run again on the next change.

#### Scenario: Failing effect
- **WHEN** one effect's function throws after a change that also updates a text
- **THEN** the text is updated and the error is in the console

### Requirement: Effects belong to their page part
An effect SHALL have an owner like any binding: when its part of the page is
replaced or left by navigation, its function SHALL NOT be called again, and a
call waiting for the server SHALL not be followed by another one.

#### Scenario: Navigation stops an effect
- **WHEN** a visitor navigates in place away from a page with an effect and a signal of the old page changes later
- **THEN** the effect's function does not run

### Requirement: Form field bindings start from the signal
On start the runtime SHALL set the live state of every field bound with
`Bind` from its signal (`value`, `checked`, or the selected option, for
inputs, `textarea` and `select` alike), without rewriting the server's
attributes, so a field the browser restored from an earlier visit shows the
signal's value.

#### Scenario: Restored field
- **WHEN** the browser restores a bound text input with the text `old` and the signal holds `new`
- **THEN** after start the field shows `new`

### Requirement: Procedure state per page
Each procedure SHALL have one pending and one failure state per page. A page
reached by in-place navigation SHALL start with `false` and the empty
string.

#### Scenario: Navigation resets state
- **WHEN** a call of `save` failed on one page and the visitor navigates in place to another page that shows `save.Failed()`
- **THEN** the new page shows the empty string

### Requirement: Markers need the page's token
The runtime SHALL accept a marker only when it carries the token announced by
the script element that loaded the runtime, and SHALL ignore every other
marker. Markup that reaches a page as data SHALL NOT bind expressions, run
handlers, call procedures or set signal values.

#### Scenario: Forged attribute
- **WHEN** user HTML on the page holds a binding attribute with a guessed or missing token
- **THEN** no expression is bound and no handler is attached for it

#### Scenario: Forged effect comment
- **WHEN** user HTML on the page holds an effect comment naming a procedure call, without the page's token
- **THEN** no effect is created and no procedure request is sent

#### Scenario: Forged end comment inside a shard
- **WHEN** user HTML inside a shard's content holds a shard end comment without the token
- **THEN** the shard's content ends at the real end comment and a re-render replaces all of it

#### Scenario: Second script element with the runtime's src
- **WHEN** a second script element with the runtime's `src` announces another token
- **THEN** nothing binds, because the announcements conflict, and one report says so

#### Scenario: Second script element in the body
- **WHEN** user HTML adds a script element announcing another token, with markers carrying that token
- **THEN** those markers are ignored; only the token of the script element that loaded the runtime counts

### Requirement: The runtime fails closed
The runtime SHALL find its own script element by the element's `src`
resolved against the document's URL or against the document base (in
navigation, against the fetched page's URL). A document in which it finds no
script element of its own with an announced token SHALL bind nothing at all;
there is no form without a token. One console message per document SHALL say
so, also in production.

#### Scenario: Base element in body content
- **WHEN** user HTML in the body of a page with a token adds a `base` element, and the page holds real markers and a forged one
- **THEN** the real markers bind and the forged one does not

#### Scenario: Own script not found
- **WHEN** the runtime finds no script element of its own while an element of the document carries a token announcement
- **THEN** no marker binds

#### Scenario: Document without a token
- **WHEN** a document announces no token at all
- **THEN** nothing binds and one console message says so, also in production

### Requirement: Data cannot derail the runtime through names
Content that reaches a page as data SHALL NOT make the runtime skip markers,
bind a marker twice or fail to start by the names of its elements: form
controls or images named like properties of DOM nodes (`nextSibling`,
`firstChild`, `attributes`, `querySelector`) SHALL have no such effect.

#### Scenario: Form control named like a node property
- **WHEN** user HTML holds a form with a control named `attributes` and, in the form, a real marker
- **THEN** the runtime starts and binds the real marker once

#### Scenario: Image named firstChild
- **WHEN** user HTML holds an image named `firstChild` before a real marker
- **THEN** the marker is not skipped

### Requirement: Token per page and per shard response
A page reached by in-place navigation SHALL be bound with that page's own
token. Content a shard renders again SHALL be bound with the token named in
that response's header; on a page with a token, a shard response without one
SHALL bind nothing.

#### Scenario: Navigation to a page with another token
- **WHEN** a visitor navigates in place to a page announcing another token
- **THEN** the new page's markers with its token are bound, and markers carrying the old page's token in it are ignored

#### Scenario: Shard response without the header
- **WHEN** a shard response arrives without the token header
- **THEN** its content is shown and nothing in it is bound

### Requirement: Short references to derived values
A short reference to a derived value SHALL resolve when its full entry stands
earlier in the same payload, at any nesting level, also when that derived
value is already known from an earlier marker.

#### Scenario: Chain of derived values
- **WHEN** `a` is a signal, `b` is derived from `a`, `c` from `b`, one text reads `c` and a second text reads `c + b`
- **THEN** both texts follow `a` when it changes

### Requirement: Two-way listeners before event handlers
On one element, the listeners of the two-way binding SHALL be added before
the event handlers, so a handler for `input` or `change` sees the signal
already updated, whatever the order of the attributes.

#### Scenario: Handler for input beside Bind
- **WHEN** an input has `{ on.Input(func() { seen.Set(name.Get()) })... }` written before `{ Bind(name)... }` and the user types `Ana`
- **THEN** `seen` holds `Ana`, not the text before the keystroke

### Requirement: Bindings between effect functions
After each effect's function, bindings SHALL be brought up to date before the
next function runs. An effect whose function has not run yet in the update
SHALL run once with the latest value.

#### Scenario: Second effect sees updated bindings
- **WHEN** the first effect's function sets a signal that a reactive text reads, and the second effect's function reads that text
- **THEN** the second function sees the new text

#### Scenario: Effect not yet run
- **WHEN** a signal changes twice in one update and an effect has not run yet
- **THEN** it runs once with the latest value

### Requirement: Effects that feed themselves
An effect whose function keeps changing the effect's own value, also across
awaited calls, SHALL be stopped after a fixed number of such self-caused runs
and reported, until the value changes for another reason.

#### Scenario: Function writes its own input
- **WHEN** an effect's function sets the signal its watched value reads, on every run
- **THEN** the effect is stopped after the fixed number of runs, reported in the console, and runs again after the value changes by another cause

### Requirement: What counts as an effect's own write
A change SHALL count as the effect's own only when its function wrote a signal
that the effect's watched value reads, directly or through derived values, and
the write changed the watched value. Writes SHALL be attributed to the effect
whose function made them through the signals that function was given, never
by timing.

#### Scenario: Write that leaves the value as it was
- **WHEN** an effect's function sets a signal its watched value reads to the value it already has
- **THEN** the write does not count toward the guard

#### Scenario: Autosave with a status signal
- **WHEN** an effect watches `draft`, and its function awaits a save and writes `status` around it, which the watched value does not read
- **THEN** the effect is never slowed or stopped, however often it runs

### Requirement: Asynchronous effect functions
Changes that arrive while an asynchronous effect function is under way SHALL
be handled as one more call with the latest value. A function still under way
after 30 seconds SHALL be reported once.

#### Scenario: Changes during a call
- **WHEN** the watched value changes three times while the function waits for a procedure
- **THEN** one more call follows with the latest value

#### Scenario: Function stuck
- **WHEN** a function is still under way after 30 seconds
- **THEN** one report is logged, not one per second

### Requirement: Click on a bound checkbox or radio
A `click` handler on a bound checkbox or radio button SHALL see the signal
already updated.

#### Scenario: Click handler beside Bind
- **WHEN** a checkbox bound to `done` has a click handler that reads `done.Get()` and the visitor checks it
- **THEN** the handler reads `true`

### Requirement: Cancelled click on a radio group
A cancelled click on a radio of a group in which none was checked SHALL leave
none checked and the signal unchanged. A handler that reads a bound signal
during a click that is then cancelled sees the value that is about to be put
back; this is known behavior.

#### Scenario: Cancelled click, none checked
- **WHEN** the visitor clicks a radio of a group with none checked and a handler cancels the click
- **THEN** no radio is checked and the signal keeps its value

#### Scenario: Handler reads during a cancelled click
- **WHEN** a click handler on a bound checkbox reads its signal and then cancels the click
- **THEN** it saw the value that is about to be put back

### Requirement: The development flag comes from the runtime's own script
The runtime SHALL read the development flag (`data-templstack-dev`) only from its
own script element.

#### Scenario: Flag on another element
- **WHEN** user HTML adds a script element with `data-templstack-dev` that is not the runtime's own
- **THEN** the runtime does not enter development mode
