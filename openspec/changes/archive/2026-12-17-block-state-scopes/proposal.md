# Proposal

## Why

`State` declared in a block's body keeps its signal "per row key and branch
across renders" (`reactive-structure`, rows and state in a body). The browser
kept a signal by a slot name the emitter chose per construct, and two siblings
entered the same slot: a branch, a row or a component's call took the signal of
a sibling that left the render, so a visitor saw one control's state in
another. Three more cases shared a slot: the children a component places, the
component values a block holds, and a row whose key held the separator the
slot path was joined with. The audit gave every scope its own name and tested
it in the browser's runtime and in the coherence suites.

## What Changes

- The emitter names each `if` branch, `switch` case, loop and call site of a
  component, of children or of a component value with an ordinal no other scope
  of its function has; a function that renders children or component values
  names its scopes too.
- The browser keeps a signal by the path of those names, written as JSON, so a
  row key never joins two names into a third.
- Tests: a runtime test per case, and coherence steps (blocks and a page's
  block) that render again after a sibling leaves and returns.

## Capabilities

### New Capabilities

- `block-state-scopes`: the scopes of a block's state.

## Impact

`internal/templgen` (`blockjs.go`, `blockcalls.go`, `blockchildren.go`,
`blockloops.go`, `blockcheck.go`), `browser/blockRender.js`
(`blockState`). Docs: `docs/blocks.md` as commit `15c523b3` wrote it.
