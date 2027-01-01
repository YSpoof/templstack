## Why

A sign-out in another tab ends this tab's live connection with the server's
`reconnect` frame, ahead of its news. The next connect only marked the page. When
that connect got no answer (a network blip, a busy server), the retry was free:
answered `gone refresh` before the news arrived, it took a tab nobody touched to
the login.

## What Changes

- From the server's `reconnect` frame until the live connection opens again, its
  answers only mark the page, however many attempts that takes.
- An open whose answer does not say that the session is gone ends this hold, so a
  later loss of the session refreshes the page as before. It does not end the
  hold of another tab's news. A refused open, which keeps none of the page's
  names, does not end this hold.
- An answer that says "gone" in that time counts as news, as the answer to the
  first connect did.
- The cost: when the server loses the session between that frame and the next
  open (a restart in that moment, an expiry during an outage that began there),
  the tab only marks itself. The two cases look the same to it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "A page told that its session is gone may fetch
  itself again".

## Impact

`browser/sessionGone.js`, `browser/liveConnection.js`, `docs/ownsessions.md`. No
API changes.
