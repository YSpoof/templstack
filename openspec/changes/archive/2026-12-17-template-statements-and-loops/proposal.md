# Proposal

## Why

The statements a template writes at its own level (`{{ x := ... }}`, and the
initializer and post statements of its `if`, `switch` and `for` nodes) run
while it renders, on the server and in the browser alike. The translator took
only an expression, or a function literal in a handler, so it could not turn
those statements into JavaScript. A render has no effects, so the statements
need rules of their own, different from a handler's.

## What Changes

- `transpile.Statements` translates a list of template-level statements to an
  arrow function of its captures that returns the final values of the
  template's locals it declares or assigns (`JS.Out`), under template rules:
  a render writes only the template's own locals and runs no call for its
  effect.
- `transpile.Range` translates the operand of a template's `range` node, a
  slice or an `int`, for the caller to evaluate once.
- Three-clause `for`, `for cond`, `for range n` and `for i := range n` are
  accepted, with per-iteration variables as Go 1.22 gives them; `range n` is
  also accepted inside function literals, where it was refused.
- Each refused form has its own message, naming what to write instead.
- Go and JavaScript give equal results for every program of a run table.

The generator's use of these entries comes in a later change: this one only
adds and pins the translator's entries; no generated file changes.

## Capabilities

### Modified Capabilities

- `expression-translation`: added requirements for template-level
  statements, their refusals, loops, and the `Range` entry.

## Out of scope

The generator's use of `Statements` and `Range` (blocks and views writing
`{{ }}` statements and loop headers with them), type switches, `fallthrough`,
`select`, `goto`, labels, and a range over a map, string, channel, function
iterator or sized integer.
