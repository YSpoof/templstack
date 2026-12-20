# Proposal

## Why

Three branches and a docs commit merged after the last specification passes,
with no change of their own:

- A follow-up of "A flash goes with the next navigation": while a flashed page
  was on screen the Navigation API driver took an older state entry, or an
  entry of the same address, as the page's own and changed nothing, and the
  History driver kept the flash on an entry of the same address; a procedure's
  redirect or `ui.Go` to an address that differs in URL state alone merged into
  the current entry under the History driver; a URL-state write the browser
  refused left the drivers believing another page was on screen.
- `rx.Dispatch` from a handler that awaited (`ui.CopyTextOf`, a procedure)
  dispatched from an element a live update had removed meanwhile, so no
  listener heard the event.
- Render keys as now built: the earlier change `render-keys-and-mutation-
  redirects` judged a key by a few direct reads and wrote its limits (a read
  through a `Derived`, a signal given to another template, a block that stops
  went untraced); a key read in statements alone had no entry in the table of
  a page the server rendered, so the default-value link of a fresh load was not
  current while the view's render marked it.
- A docs commit stating that each listener of an event is a turn of its own.

## What Changes

- `url-state`: "Render keys" is the rule as built: a key is a render key unless
  every use of its signal is followed (uses that make one: a statement or
  component-argument `Get`, the signal given to a component that does not
  follow every use, a helper call or method value, a `Derived` of the key, a
  read in a block that stops, `var` declarations alike). A render key reaches a
  server-rendered page through the signal table whether or not markup reads it.
  The three limits of the earlier change are lifted; the remaining ones are
  stated as limits. A field bound to a render key warns (new requirement). The
  warning of a `Set` names the first use of any kind. "A navigation that
  changes a render key shows the page" loses the one known difference and says
  a refused write leaves the page on screen as it was. "A flash goes with the
  next navigation": no entry counts as its own while a flashed page is on
  screen (the same address, a fragment alone), `ui.Go` and a GET form are
  fetched, a flash the page region read, a document loaded with a flash, a
  forged mark; the limit of a fragment link. "Back and forward between URL
  states" says the same.
- `client-navigation`: "Back and forward fetch again" names the same-address
  and fragment entries; "History of a redirect": a procedure's redirect and
  `ui.Go` push an entry under both drivers, only a link or form to the page on
  screen reuses the current one; "Which links are current" and "Links to the
  page on screen" lift the default-value limit (`defectDefaultMark` of the
  earlier change).
- `client-reactivity`: "Dispatching an event from a handler" and "Dispatching
  from an Effect": an event dispatched after its element left the document
  starts at the first node of the path it had at the start still in the
  document; the limit of an `Effect`'s function that awaits.
- `resources`: "Warnings about resource reads": a read of a value `Derived`
  from a URL-state key in the argument does not warn.
- `browser-runtime`: "Pending field writes": each listener of an event is a
  turn of its own.

The wording "another generation than the one a layout live shard holds" of the
scenario "Live shard that missed a frame" (`client-navigation`) is kept: it is
what `browser/region.js` `refreshKept` does (the destination's generation
against the one the instance holds); `browser/live.js` `catchUp` compares a
join with the generation the connection knows, a different rule that the
`live-shards` specification states.

## Impact

`browser/navigateApi.js`, `browser/navigateHistory.js`,
`browser/navigatePage.js`, `browser/appEvents.js`, `browser/handlers.js`,
`browser/triggers.js`, `browser/urlState.js`, `browser/runtime.js`,
`internal/templgen/renderkeys.go`, `internal/templgen/renderkeyrewrite.go`,
`internal/render/table.go`, `rx/query.go`, `rx/ref/renderkey.go`; docs
`urlstate.md`, `layouts.md`, `sessions.md`, `handlers.md`, `handleroptions.md`,
`testing.md`, `migrationrecipes.md`. Specs `url-state`, `client-navigation`,
`client-reactivity`, `resources`, `browser-runtime`. No code in this change.
