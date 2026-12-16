# Proposal

## Why

An audit of add-browser-calls-three found that the morph applied any kept
element's `style` through `cssText`, which let an injected `style` attribute
pass a strict policy; that the static declarations of a `Style` element were
lost when its first binding read kept state; that an empty reactive value
removed a static declaration of the same property; and that the row-state
warning fired where no path writes after a wait.

## What Changes

- The runtime writes styles through the style object only for an element
  with a `Style` marker of the page's token, parsed from the server's own
  form (`name:value;`); no `cssText`. Other elements get the attribute.
- The static declarations come back before any `Style` binding applies.
- An empty value falls back to the static declaration, as the server
  renders it; nothing is written at bind.
- The row-state warning follows control flow.
- `e.TargetData` refuses `ts-` and `templstack-` names.
- `AlignNearest` leaves a child that covers the visible area.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`, `browser-runtime`, `templ-integration`,
  `expression-translation`.

## Impact

- `browser/style.js` (new), `browser/bind.js`, `browser/morph.js`,
  `browser/refs.js`, `browser/handlers.js`, `internal/transpile/prevent.go`,
  `internal/transpile/dispatch.go`; docs.
