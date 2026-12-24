## Why

A navigation that shows the path already shown (a pager, a search, a form
that comes back to its page) was typed `forward` or `back` like a change of
page, so CSS written by those types slid the whole page, and no element
decides for back, forward or a form's redirect.

## What Changes

- A navigation that shows the path of the page on screen carries the type
  `same` beside `forward` or `back`, under both drivers; a shard's transition
  never does.
- The opt-in is unchanged; CSS can still or restyle such a transition.
- The docs say what navigates: a link or GET form that changes a render key is
  animated; the render of a write of a render key and a refresh are not, their
  redirect to another page is (already so).
- `examples/transitions` stills `same`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: MODIFIED "Transition types" and "View transitions are
  opted in".

## Impact

`browser/current.js` (`samePath`), `browser/navigatePage.js`,
`browser/transition.js`, `browser/testdata/protocol.json`,
`docs/transitions.md`, `docs/reference.md`, `examples/transitions`,
`examples/README.md`.
