# Proposal

## Why

The change `generic-component-binds-rows` let a generic component bind a field
of the rows of its type parameter, checked at each call. Built on it, the
generator hung on a recursive component that passes a path on through a
pointer field (`@Fields(rows, key, c.Next)`): the path of the field's name
grew on every pass of a fixed point. A pointer field a struct literal leaves
out was read as `""` and reported as `has no field ""`. A generic row bind on
`<details>` panicked in `OpenRef` at render where a non-generic one fails at
generation; two bad constants at one call lost one error (errors were keyed
by position); and a constant `"Key"` written in the component was reported at
every call. What the generator follows of a field's name, and what it leaves
to the render, was not written down.

## What Changes

- A field name or a helper path passed on through components is followed up
  to eight fields deep (`maxPathFields`). Beyond that the generator cannot
  follow it: a generic row bind's field is checked when the template renders,
  a helper's form path stops the view (`stopFieldPath`). A recursive
  component that passes a path on through a pointer field generates and ends.
  A pointer field a struct literal leaves out is a path the generator cannot
  follow, not `""`.
- A generic row bind on `<details>` needs a bool field: checked at each call,
  with the message of the non-generic bind prefixed by the call (a direct
  call, through a component that passes the field on, a constant in the
  component).
- Every fault of a call is reported (two bad constants at one call: both). A
  constant `"Key"` written in the generic component is reported once, at the
  component, also with no caller, not at each call.
- Written down what is followed: calls in `.templ` files, by name, of generic
  components of the same package or of another package of the same module;
  the name a constant, `f.Name(...)` with constant parts, a field of a struct
  literal, or a parameter or a field of one. Everything else is checked at
  render: a panic naming the field (`rx.BindAt: view.Line has no field
  "Nope"`), a 500 with the error page for the visitor.
- `BindAt(...)` passed to a component as attributes is a generation error
  (a `templ.Attributer` parameter by the rewrite; with `templ.Attributes` the
  call does not compile).
- Coherence: a bool field as a checkbox through a generic component, rows
  that start empty, and one field name of two kinds across two row types.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "A generic component binds rows of its type
  parameter".
- `client-reactivity`: "Keyed binding checked before serving", "Details
  binding refusals".
- `forms`: "Paths through generic form helpers".

## Out of scope

Following a field's name through components of another module, methods of a
generic type, components held in a variable or calls from `.go` files: left to
the render.
