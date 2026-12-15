## ADDED Requirements

### Requirement: Details binding
`{ Bind(signal)... }` on a `<details>`, with a boolean signal, SHALL bind
its open state both ways: the server SHALL write `open` when the signal is
true, the element SHALL follow the signal, and the signal SHALL take the
open state the element has when it reports a toggle, whoever caused it (the
visitor, a named group, a script). The binding's own write SHALL set
nothing new.

#### Scenario: Visitor opens
- **WHEN** a closed `<details { Bind(open)... }>` is on a page with `@Text(open.Get())` and the visitor clicks its summary
- **THEN** the signal holds `true` and the text shows `true`

#### Scenario: Handler closes
- **WHEN** the element is open and a handler runs `open.Set(false)`
- **THEN** the element is closed and the signal holds `false`, set once

#### Scenario: Server writes open
- **WHEN** a page renders `<details { Bind(open)... }>` with `open` holding true
- **THEN** the element has the `open` attribute; with `open` false it has none

### Requirement: A bound details works as a bound checkbox
Where the signal of a bound `<details>` may come from, a signal shared by
several elements and a part of the page rendered again SHALL work as for a
bound checkbox: after a shard update the element shows the signal, which
holds the visitor's state unless the server renders another value for a
signal the visitor left alone since the request. `BindField` and `BindAt`
with a field of a boolean type SHALL bind a `<details>` the same way.

#### Scenario: Two elements on one signal
- **WHEN** two `<details>` without a `name` are bound to one signal and the visitor opens one
- **THEN** both are open

#### Scenario: Named group
- **WHEN** three `<details name="faq">` are bound to three signals, the first is open and the visitor opens the second
- **THEN** the browser closes the first, its signal holds `false` and the second's holds `true`

#### Scenario: Shard rendered again
- **WHEN** a bound `<details>` inside a shard is open because the visitor opened it, and the shard renders again with its signal true
- **THEN** the element is the same element and stays open

#### Scenario: Field of a struct
- **WHEN** a `<details { BindField(panel, "Open")... }>` is on a page and the visitor opens it
- **THEN** `panel` holds a copy of its struct with `Open` true

### Requirement: Details binding refusals
The generator SHALL refuse, at the marker, `Bind` on a `<details>` with a
signal that is not of a boolean type, and `BindField` or `BindAt` there with
a constant field name whose field is not a boolean. It SHALL refuse the
options `Lazy` and `Debounce` on a `<details>`.

#### Scenario: String signal on details
- **WHEN** a template writes `<details { Bind(title)... }>` with `title` a `Signal[string]`
- **THEN** generation fails with `Bind on <details> takes a bool signal: its open state`

#### Scenario: Options on details
- **WHEN** a template writes `<details { Bind(open, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle

## MODIFIED Requirements

### Requirement: No second checked attribute
The server SHALL write no `checked` attribute for `Bind` of a `bool` signal
on a checkbox that writes its own `checked` attribute whatever the data, and
no `open` attribute for `Bind` on a `<details>` that writes its own `open`
attribute whatever the data.

#### Scenario: Checkbox with its own checked
- **WHEN** a page renders `<input type="checkbox" checked { Bind(news)... }/>` with `news` holding true
- **THEN** the `input` element has exactly one `checked` attribute

#### Scenario: Details with its own open
- **WHEN** a page renders `<details open { Bind(more)... }>` with `more` holding true
- **THEN** the `details` element has exactly one `open` attribute

### Requirement: Only where the element is seen
The two requirements above SHALL apply where `Bind` is spread directly on the
element in a template. A Go helper's `ref.BindRef` SHALL write `value`, or
`checked` for a `bool` signal, whatever the element it ends on. A helper for a
`<details>` SHALL wrap the binding in `ref.OpenRef`, which writes `open` in
place of `checked` and fails the render for a binding that is not of a
boolean. `Bind` passed to a component is refused (templ-integration,
forwarded attributes).

#### Scenario: Helper on a select
- **WHEN** a Go helper returns `ref.BindRef(ctx, status)` and a template spreads it on a `select`
- **THEN** the `select` has a `value` attribute; a helper for a `select` returns `ref.BindContentRef(ctx, status)` instead, which writes the marker alone

#### Scenario: Helper on a details
- **WHEN** a Go helper returns `ref.OpenRef(ref.BindRef(ctx, more))` with `more` holding true and a template spreads it on a `details`
- **THEN** the `details` element has an `open` attribute and no `checked` attribute
