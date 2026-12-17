# Proposal

## Why

A page loads the runtime as one module script whose static graph is about
70 files. When any of them fails to fetch (a network change while the page
loads, a dropped connection), the browser runs none of the runtime: the
page stays plain server HTML for good, and no code of the runtime can
notice.

## What Changes

- `ui.Scripts()` writes a deferred classic script, `runtime-HASH/recover.js`,
  right before the runtime's module script, with the render's nonce. When
  the runtime's element fires `error`, it reloads the page once, under the
  loop stop of a start-up module that fails (one reload a minute per tab,
  `templstack.goneReloads`), when the page is shown.
- The answer to a request that is not GET or HEAD, and to a navigation in
  place, leave the element out; the head digest does not count it.

## Capabilities

### Modified Capabilities

- `browser-runtime`: adds "A runtime that fails to load reloads once".
- `page-rendering`: "Preload list follows the import graph" counts
  `recover.js` among the files a page requests at start.
