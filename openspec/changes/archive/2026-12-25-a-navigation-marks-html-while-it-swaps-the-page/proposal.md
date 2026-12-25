## Why

CSS could tell a move back only during a view transition. Where none runs (no
opt-in, `paths` within one path, `off`), a card that animates in when it is
new animated in again on back.

## What Changes

- While a navigation in place swaps the page, with or without a view
  transition, `html` holds `data-templstack-navigation`: `forward` or `back`,
  and `same` beside it within one path.
- It is removed when the view transition ends, else after the swap's first
  rendered frame, or after 200 ms where no frame comes.
- It is set by no other update of the page, and a navigation neither copies
  nor removes it with the other attributes of `html`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "A navigation marks html while it swaps the
  page"; MODIFIED "Attributes of the html element".

## Impact

`browser/transition.js`, `browser/navigatePage.js`, `browser/navigateSwap.js`,
`browser/testdata/protocol.json`, `docs/transitions.md`, `docs/reference.md`,
`docs/navigation.md`.
