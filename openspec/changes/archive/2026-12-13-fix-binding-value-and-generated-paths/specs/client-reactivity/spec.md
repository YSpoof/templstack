# Spec Delta

## ADDED Requirements

### Requirement: No value attribute where Bind has no use for one
The server SHALL write no `value` attribute for `Bind` on a `textarea` or a
`select`, which have none, nor on an `input` that writes its own `value`
attribute whatever the data, which keeps that one alone. An `input` without
its own `value`, or with one only inside a conditional attribute, SHALL get
the signal's text form as its `value`.

#### Scenario: Select
- **WHEN** a page renders `<select { Bind(status)... }>` with `status` holding `active`
- **THEN** the `select` element has no `value` attribute

#### Scenario: Input with its own value
- **WHEN** a page renders `<input type="search" value="" { Bind(q)... }/>` with `q` holding `go`
- **THEN** the `input` element has exactly one `value` attribute, `value=""`

#### Scenario: Input without a value
- **WHEN** a page renders `<input type="text" { Bind(q)... }/>` with `q` holding `go`
- **THEN** the `input` element has `value="go"`

#### Scenario: Value in a conditional attribute
- **WHEN** a page renders `<input type="text" if custom { value="x" } { Bind(q)... }/>` with `custom` false and `q` holding `go`
- **THEN** the `input` element has `value="go"`

### Requirement: No second checked attribute
The server SHALL write no `checked` attribute for `Bind` of a `bool` signal
on a checkbox that writes its own `checked` attribute whatever the data.

#### Scenario: Checkbox with its own checked
- **WHEN** a page renders `<input type="checkbox" checked { Bind(news)... }/>` with `news` holding true
- **THEN** the `input` element has exactly one `checked` attribute

### Requirement: Only where the element is seen
The two requirements above SHALL apply where `Bind` is spread directly on the
element in a template. A Go helper's `ref.BindRef`, or `Bind` passed to a
component as an attribute value, SHALL write `value`, or `checked` for a
`bool` signal, whatever the element it ends on.

#### Scenario: Helper on a select
- **WHEN** a Go helper returns `ref.BindRef(ctx, status)` and a template spreads it on a `select`
- **THEN** the `select` has a `value` attribute; a helper for a `select` returns `ref.BindContentRef(ctx, status)` instead, which writes the marker alone

## MODIFIED Requirements

### Requirement: Marker calls outside templates
A marker call in Go code outside a template SHALL fail the render with a
message that the call has to stand in a template. Only `Bind` and
`BindGroup` have forms for Go helpers: `ref.BindRef(ctx, s)` and
`ref.BindGroupRef(ctx, s, value)`, and `ref.BindContentRef` for a `textarea`,
a `select`, an `input` that writes its own `value` and a checkbox that writes
its own `checked`, in package `github.com/yspoof/templstack/rx/ref`.

#### Scenario: Text in a plain Go function
- **WHEN** a `.go` file calls `rx.Text(count.Get())` as a plain Go expression
- **THEN** the render fails, and the error says that the call has to stand in a template

#### Scenario: Bind in a Go helper
- **WHEN** a Go helper returns `ref.BindRef(ctx, name)` for a spread on an input
- **THEN** the input is bound like one written with `Bind`

#### Scenario: Bind in a Go helper for a select
- **WHEN** a Go helper returns `ref.BindContentRef(ctx, status)` for a spread on a `select`
- **THEN** the `select` is bound like one written with `Bind`, without a `value` attribute
