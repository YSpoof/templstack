# Proposal

## Why

A generic form helper, `templ Field[T any](f ui.Form[T], name string)`,
spreads `f.Field(name)` or `f.ErrorFor(name)` with a path it cannot check
against an input type. The server panics for a path the form's input lacks,
while the browser rendered it: a block or a view that passed any path to such a
helper built, and the two sides disagreed.

A pager whose links go through `templ.URL(link(p))`, a function value's
result, had no coherence case: the rule that `templ.URL` sanitises the same
bytes in the browser as on the server was tested for the expression, not for
a view or a block.

## What Changes

- Each component carries a summary of the paths it leaves to its callers (the
  parameter that passes the path, a field of it, or a constant), through
  helpers of its package and of other packages of the module, to a fixed point.
- A call that passes a form of a named input type resolves the path at the
  call: a constant, `f.Name` with constant parts, or a struct literal's
  constant field. A path the input lacks is a generation error naming the call;
  any other path stops the view or the block (`stopFieldPath`); a helper whose
  spread's path is neither its parameter nor a field of one stops its own.
- `templ.URL` of a function value's result builds in views and blocks and
  writes the server's bytes: new coherence cases of a pager.

## Capabilities

### Modified Capabilities

- `reactive-structure`: a generic helper's paths are checked at its calls.
- `forms`: the generation error of a call.
- `formatting`: `templ.URL` of a function value's result in a view and a block.

## Impact

`internal/templgen/helperpaths.go` (`pathUse`, `helperPaths`, `pathsAt`),
`blockform.go` (`pathStop`), `blockcalls.go`, `passwords.go` (`generateFor`).
The fingerprint of a component's forms (`formPrint`) is unchanged.
