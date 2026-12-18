# Proposal

## Why

An application keeps its rules on its own types (`order.Total()`,
`money.Label()`). The translator took functions but not methods, so a
template had to call a function that wrapped the method, or the page wrote
text on the server that the browser could not rewrite.

## What Changes

- A method with a value receiver, declared on a named type of the
  expression's package or of another package of the module, is translated
  as a function whose first parameter is the receiver, in every call form:
  `x.M()`, the method expression `T.M(x)`, a receiver that is a field, an
  element, a chain, a signal's value, a promoted method.
- It follows every rule of a called function (naming, one definition per
  expression, rejections, recursion, other packages); a rejection in it
  names the method.
- The receiver is a copy, as in Go.
- Each refusal has its own message: a pointer receiver, a call through a
  pointer, through an interface, promoted through an embedded pointer or from
  an unexported embedded field, a method of a generic type, a receiver
  type with an unexported field, a package variable or a recursion in the
  body, and a method used other than by calling it.
- Go and JavaScript give equal results for the run programs.

## Capabilities

### Modified Capabilities

- `expression-translation`: added requirements for methods of module
  types and their refusals.

## Out of scope

Methods of the standard library and of other modules (refused as their
functions are), pointer receivers, interfaces, method values.
