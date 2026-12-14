# Proposal

## Why

Two controls that do the same thing, such as a button and Enter in a field,
need the same handler logic twice today, or a component, or a `Ref` on the
button with `.Click()`. A handler cannot name a function of its template:
a function variable declared outside the handler is a capture of function
type, which is rejected.

## What Changes

- A template may declare a shared function once, as a local variable set to
  a function literal (`{{ choose := func() { ... } }}`), and use it from
  several handlers of the same component, children blocks included. Its
  captures are read where each handler is written, as for a literal
  written in place.
- A handler may give it as its function (`{ on.Click(choose)... }`) or call
  it in its own body (`choose()`). The second form lets two handlers on
  different events, with different options, run the same logic.
- A shared function may do what a handler may: read and set signals, call
  procedures, dispatch events, use element references, call package
  functions and other shared functions. Its body is held to the rules of
  each handler that reaches it.
- A shared function that waits for a procedure call or a stream makes each
  call of it wait. `e.PreventDefault()` after such a call, or in a loop that
  holds one, is rejected, as for a procedure call today. A nested function
  literal may not call a shared function that waits or sets an optimistic
  value, as it may not do either itself.
- A shared function with an `Event` parameter can only be given as a
  handler's function, not called.
- A shared function is refused in reactive values (`Text`, `Attr`,
  `Derived`, toggles, an `Effect`'s watched value). Plain text `{ f() }`
  that calls one reading state renders once, with a warning. Values keep
  using package functions, which take values. `Effect` functions may call
  shared functions.
- Rejected: a function variable that is not set once to a function literal
  of the component (a parameter, a call result, a package variable, a
  variable assigned again, redeclared, assigned by `range`, or whose address
  is taken), parameters and
  results that are not value types, a capture that names another variable
  at the handler, and a waiting shared function called from a nested
  function literal. Each message names the function; rejections inside its
  body follow the `in function F:` form of package functions.
- Each handler carries its own copy of every shared function it reaches.
  Output of every handler that reaches none is byte-identical.
- Documentation in `docs/reactivity.md`, `docs/expressions.md` and
  `docs/templates.md`; a row in `examples/handleroptions`.

Not in this change: a handler marker as a value, a function that crosses a
component boundary, shared functions in reactive values, signal parameters
for package functions.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: an event handler's function may be the name of a
  shared function; how a shared function is declared, where it may be used,
  and the rejections at the template.
- `expression-translation`: a shared function is not a capture; its body
  travels with each handler that reaches it; waiting, `PreventDefault`
  placement and error positions across the call.

## Impact

- Code: `internal/transpile` (new `shared.go`; `call.go`, `expr.go`,
  `path.go`, `transpile.go`, `prevent.go`, `order.go`, `funcs.go`,
  `optimistic.go`), `internal/templgen` (`handlers.go`, `triggers.go`: a
  handler given by name; `implicit.go`: the warning), `internal/coherence`
  (a new case shape, new case file).
- API: a new entry point `transpile.Handler` for a handler given by name;
  `transpile.Expr` keeps rejecting a shared function used as a value. No
  new name for templates: `on.Click(choose)` already type-checks, since
  `on.Handler` is `func() | func(rx.Event)`.
- Output: unchanged for every handler that reaches no shared function. One
  that does carries one definition per shared function it reaches.
- No new dependency.
