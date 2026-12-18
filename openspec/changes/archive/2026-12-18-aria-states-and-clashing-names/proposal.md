# Proposal

## Why

`aria-busy?={ x.Pending() }` builds and runs, and writes `aria-busy` with no
value, which WAI-ARIA reads as false: a screen reader never hears that work
is under way, and nothing in the build said so. The right form,
`aria-busy={ strconv.FormatBool(...) }`, could not follow state in a view,
because the browser had no `strconv.FormatBool`. Two declarations that gave
one registry of `ui` the same name panicked only when the program started,
and a policy that looks harmless, `ui.Drop` on a procedure with an argument,
silently dropped the second of two different calls.

## What Changes

- `aria-NAME?={ ... }` is a generation warning at the attribute's name; the
  generation still succeeds. A value (`aria-busy={ ... }`) and a boolean HTML
  attribute written with `?=` are not warned.
- `strconv.FormatBool` is an expression the browser runs (`$.formatBool`):
  an ARIA state written `aria-NAME={ strconv.FormatBool(cond) }` or
  `If(cond, "page", "false")` follows state in a view.
- Two declarations of the module whose constant names clash in one registry
  are a generation error at the later declaration, naming the other's place:
  procedures, streams and resources share one registry; shards, forms and
  events have one each. A name computed at run time stays with the panic at
  start.
- The browser's `drop` sends only the first of two calls with different
  arguments and `latest` the last; written as scenarios of the two policies.

Limits the documentation states: a `templ.Attributes` spread is not warned
about; a `bool` there writes the bare name, so write the string
(`"aria-modal": "true"`).

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the ARIA warning; the registry clash error.
- `expression-translation`: `strconv.FormatBool`, and an ARIA state that follows state.
- `browser-runtime`: the policies are kept per procedure, not per arguments.

## Impact

`internal/templgen` (`ariastates.go`, `registries.go`, `check.go`,
`templgen.go`), `internal/transpile` (`stdcall.go`), `browser/expr.js`,
`docs/templates.md`, `docs/expressions.md`, `docs/functions.md`,
`docs/resources.md`, `docs/server.md`, `docs/testing.md`, the coherence trees
that write ARIA states with a value.
