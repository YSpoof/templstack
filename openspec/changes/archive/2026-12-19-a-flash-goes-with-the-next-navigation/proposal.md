# Proposal

## Why

Two branches merged after the last specification pass, with no change of
their own:

- A flash is read once (`ui.Flashed`): the next render of the same address
  shows none. A page whose layout showed one kept it on screen after the next
  navigation in place, which replaced the page region alone or, for a change
  of URL state alone, nothing; a fresh load of any address shows none.
- A Chrome check, `TestFreshLoad`, drives a click path through a route tree
  written as an application writes it (a pager, a search by GET form, filter
  links, wizard steps, form redirects, a key read both followed and in a
  statement, back and forward) and compares each step with a fresh load of the
  address it ended at, in both navigation modes. It is the proof of rules that
  several requirements state, and it records the one difference still
  skipped.

## What Changes

- `flash-messages`: a page whose render got a flash announces
  `data-templstack-flashed` on the framework's script element; where a layout
  shows it, the frame digest differs from the next render's.
- `url-state`: while a page that showed a flash is on screen it has no
  URL-state keys for the runtime: every navigation from it (link, GET form,
  `ui.Go`, `ui.Replace`, back, forward, also one that changes URL state alone)
  is fetched and replaces the body, so the flash is gone, under both drivers
  and in both navigation modes. A page whose render got no flash is unchanged.
  A write of URL state without a navigation leaves the flash: a limit. The
  requirements on back and forward between URL states, links that change only
  URL state, `ui.Go` and `ui.Replace` to URL state say it. "URL-state changes
  keep the document" adds that local state stays and the page shown equals a
  fresh load; "A navigation that changes a render key shows the page" adds the
  fresh-load equality, both with scenarios that name `TestFreshLoad` and its
  steps.
- `client-navigation`: `Back and forward fetch again` says the same for a
  flashed page; `Links to the page on screen` and `A mutation's redirect
  always fetches its destination` add the fresh-load equality with scenarios
  from `TestFreshLoad`; `Which links are current` states the one known
  difference as a limit a later change lifts: a key read only in statements is
  unknown to the marking of a server-rendered page, so its default-value link
  is not current on the bare address after a fresh load.

## Impact

`ui/flash.go`, `ui/head.go`, `ui/render.go`, `browser/bind.js`,
`browser/navigatePage.js`, `browser/e2e/freshload/**`; docs `sessions.md`,
`layouts.md`, `reference.md`. Specs `flash-messages`, `url-state`,
`client-navigation`. No code in this change.
