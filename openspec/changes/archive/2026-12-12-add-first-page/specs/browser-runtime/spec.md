# Spec Delta

## Purpose

Makes a server-rendered page interactive in the browser: holds the signals,
runs the translated expressions and updates the document when a signal
changes.

## ADDED Requirements

### Requirement: Start from the server HTML
On load the runtime SHALL find every binding in the document, create each
signal once with the value the server wrote, and leave the rendered content
as it is. It SHALL need no inline script and no `eval`.

#### Scenario: Same signal in two bindings
- **WHEN** two bindings capture the same signal
- **THEN** a change through one is seen by the other

#### Scenario: Nothing changes on load
- **WHEN** the runtime starts on a freshly rendered page
- **THEN** the visible text and attributes are the same as before it started

### Requirement: First run never rewrites server output
The first run of a binding SHALL NOT rewrite the text or attributes the
server wrote. It SHALL only set the live `value`, `checked` and `selected`
state of form fields from the binding's value, since the browser may have
restored a different state.

#### Scenario: Text left as rendered
- **WHEN** the runtime starts on a page whose reactive text the server rendered
- **THEN** the text node is the same node with the same content

#### Scenario: Restored input value
- **WHEN** the browser restored an input bound to `value` with text that differs from the server's value
- **THEN** after start the input shows the binding's value and its `value` attribute is unchanged

### Requirement: Text follows signals
When a signal read by a reactive value changes, the runtime SHALL evaluate
the expression again and replace the rendered text with the text form of the
new value. Expressions that did not read the signal SHALL NOT run.

#### Scenario: Counter text
- **WHEN** a signal shown by `@Text(count.Get())` changes from `1` to `2`
- **THEN** the text changes from `1` to `2`

#### Scenario: Unrelated binding
- **WHEN** signal `a` changes and a binding reads only signal `b`
- **THEN** that binding's expression is not evaluated

### Requirement: Attributes follow signals
When a signal read by a reactive attribute changes, the runtime SHALL update
the attribute: a boolean adds or removes it, any other value sets its text
form. For `value`, `checked` and `selected` the element's live state SHALL be
set as well. An input the user is typing in SHALL keep its cursor position
when the new value equals what it already shows.

#### Scenario: Hidden toggled
- **WHEN** the expression of `Attr("hidden", !open.Get())` becomes `false`
- **THEN** the `hidden` attribute is removed

#### Scenario: Two-way input
- **WHEN** an input has `Attr("value", name.Get())` and an input handler that sets `name`, and the user types in the middle of the text
- **THEN** the cursor stays where the user typed

### Requirement: Event handlers
The runtime SHALL attach each event handler to its element and call the
translated function when the event fires. A handler with an `Event`
parameter SHALL receive a snapshot taken when the event fired: the value and
checked state of the element the handler is attached to, not of the element
the event started on, and the key of a keyboard event.

#### Scenario: Click handler
- **WHEN** an element with a click handler is clicked twice
- **THEN** the handler runs twice

#### Scenario: Click on a child element
- **WHEN** a click handler on `<button value="b">` reads `e.Value()` and the visitor clicks a `span` inside the button
- **THEN** `e.Value()` returns `b`

#### Scenario: Snapshot while waiting
- **WHEN** a handler on an input waits for a procedure call and the user types more before it reads `e.Value()`
- **THEN** `e.Value()` returns the text the input held when the event fired

### Requirement: Updates are batched
Signal changes made in one event handler SHALL lead to one update of each
affected binding, after the handler returns. A binding that keeps triggering
itself SHALL be stopped after a fixed number of runs and reported in the
console.

#### Scenario: Two writes, one update
- **WHEN** a handler sets a signal twice
- **THEN** each binding reading it updates once, with the last value

### Requirement: Failures stay local
An expression or handler that throws SHALL be reported in the console and
SHALL NOT stop other bindings from updating.

#### Scenario: Panic in one binding
- **WHEN** one binding's expression divides by zero after a signal change
- **THEN** the other bindings reading that signal still update
