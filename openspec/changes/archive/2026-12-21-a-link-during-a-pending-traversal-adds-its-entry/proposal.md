# Proposal

## Why

Under the Navigation API driver a link or GET form followed while a back or
forward had reached its entry, its page not on screen yet, replaced that
entry: the browser commits a traversal at once, so the address was the entry's
and the link read as a link to "the address on screen". The History driver
added an entry (an entry is its address's text; the page on screen is another
entry's). The archived change `2026-12-21-an-entry-is-its-address-text` wrote
that as a difference between the drivers ("treats it as a replace, as before").
The difference is gone: the driver now keeps the key of the entry whose page is
on screen (`shownKey`) and of the entry a back or forward reached
(`reachedKey`), and starts a push of its own for such a link or form
(`browser/navigateApi.js`).

## What Changes

- `client-navigation` ADDED "A link during a pending back or forward adds its
  entry": the rule, its limits (a replace the application asked for, a push
  still loading, the traversal's page shown, a change of URL state alone, a
  push stopped before it committed, a page that failed to bind) and the
  columns History / API with precommit / API without precommit.
- `client-navigation` MODIFIED "Link to the page already shown": a pointer to
  that requirement.
- `url-state` MODIFIED "Query pairs are compared by key": the Navigation API
  driver no longer replaces; it is under both drivers.

## Accepted differences (notes, not requirements)

- A plain multi-page site would keep the entry it was leaving: a link followed
  while a back loads would replace the entry reached, as the browser does.
  The runtime adds an entry (`docs/navigation.md`).
- Without precommit handlers (Safari) a push still loading has committed its
  entry: a link followed meanwhile to the address of a back's entry lands after
  that committed entry (`[/a, /c, /a]` where the other two give `[/a, /a]`),
  which the History driver, writing a push's entry at the swap, does not have.

## Not run

The Chrome case `browser/e2e/pendingback_e2e_test.go`
`TestLinkDuringPendingBackInTheBrowser` (subtests `api` and `history`) is
written and not run yet: no scenario cites it until it passes.

## Impact

Specification only: `browser/navigateApi.js` (`shownKey`, `reachedKey`,
`reachedUnshown`, the click and submit listeners) and `browser/navigateHistory.js`
(`enter`, `onScreen`) are unchanged here; `docs/navigation.md` already says it.
