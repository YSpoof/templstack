## Why

A tab whose session no longer exists (a server restart, an expired session,
a sign-out elsewhere) kept showing the signed-in page: its live shards were
refused and nothing told it why. The framework cannot tell a missing session
from any other refusal by a status or a redirect, so the application's guard
says it.

## What Changes

- `ui.SessionGone(w, refresh)`: a guard that refuses a request without a
  valid session sets `X-Templstack-Session: gone` or `gone refresh`. The
  framework never sets the header by itself.
- The live connection's answer and the answer to an update of its names carry
  what the guards of refused live shards said, unless another answer ended the
  connection's session during the checks.
- The page marks its `html` element with `data-templstack-session="gone"` and
  clears it when a page is shown, a live shard is kept at an open without the
  header, or the session changed.
- With `gone refresh` the page fetches itself again, so its guard leads to the
  login: for a session the server lost or let expire. After another tab's news
  of a session change, or a connection the server renewed, answers only mark
  the page until it is shown anew (and, but for the live connection's, until
  the visitor acts), so a tab nobody touched is not navigated by a sign-out
  elsewhere. It never asks the visitor anything and cannot loop.
- An application whose guards never send the header sees no change.

A guard that hides a page's existence behind a 404 must not call it, and a
session store that fails is a 503, not a missing session (`ui.SessionGone`'s
documentation). With a session cookie of its own an application passes
`refresh` only for a session it can tell expired or lost from one it signed
out.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sessions`: ADDED "A guard says that a request came without a session".
- `live-shards`: ADDED "The live connection tells what a live shard's guard
  said of the session"; MODIFIED "The connection's answer carries the cookies
  of its checks".
- `browser-runtime`: ADDED "The page marks a session that a guard says is
  gone", "A page told that its session is gone may fetch itself again".
- `client-navigation`: MODIFIED "Attributes of the html element".

## Impact

`ui` (`sessiongone.go`, `liveserve.go`, `livenames.go`) and the browser
runtime (`sessionGone.js`, `stale.js`, `liveConnection.js`, `runtime.js`,
`sessionNews.js`, `navigateFetch.js`, `navigateSwap.js`). New public API `ui.SessionGone`; new response header
`X-Templstack-Session`; new attribute of the `html` element.
