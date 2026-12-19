# Proposal

## Why

Two changes of today (`pending-writes-survive-an-update`,
`reads-asked-again-after-a-network-failure`) wrote rules their follow-ups
corrected, so some of their sentences and scenarios are now wrong:

- A waiting write of a field, and a debounced handler's pending run, passed
  to any new binding of the same element. An unkeyed list pairs its rows by
  position, so a removed or reordered row gave its text to another row's
  field, and its run to another row's handler; a field bound to another
  record by the new render showed and wrote the old record's text.
- The live connection asked again, when the browser reported `online` and
  when it reopened, for every member whose last request failed, also one
  refused with a final status (403, a stale page's 412): a useless request
  each time.
- The keepalive budget a lasting call checked counted only lasting calls: a
  detach of the live connection or the abort of direct uploads used the
  browser's 64 KiB too, unseen, so a call that fit alone could be refused.
- A lasting call's failure was specified for one moment only; the two (page
  still current, page released) differ.

## What Changes

- A waiting write (`lazy`, `debounce:N`) is taken over only by a binding of
  the same target: the same signal and, for a row or struct field, the same
  key and field (`browser/model.js` `claimTarget`, `browser/keyedModel.js`).
  Otherwise the field shows its new target's value and the old text is
  written to its own target once the update is bound; the text of a keyed
  row that is gone is dropped, without a development-mode console error.
- A debounced handler's pending run is taken over only by a handler with
  equal captures (a signal by identity, anything else as the render wrote
  it); otherwise it is dropped (`browser/handlers.js`, `browser/wire.js`).
- `online` and a reopened connection ask again only for a member whose
  request got no answer or a status that is not final
  (`browser/live.js` `askAgain`).
- One keepalive budget for the runtime's own keepalive requests: lasting
  calls, the live connection's detach and the direct-upload abort hook
  (`browser/procedure.js` `keepaliveTake`); one that does not fit goes
  without keepalive.
- A lasting call that fails while its page is the current one is reported as
  any failed call; after its page was released it is lost without an event
  or a console line.

## Impact

Specs `browser-runtime`, `live-shards`, `direct-uploads`. Code already
built (`browser/model.js`, `keyedModel.js`, `handlers.js`, `wire.js`,
`live.js`, `procedure.js`, `formDirect.js`); no code changes here.
