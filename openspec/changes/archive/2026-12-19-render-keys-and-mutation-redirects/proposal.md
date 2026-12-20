# Proposal

## Why

Three branches merged after the last specification pass, with no change of
their own:

- A page that reads a `Query` key where the browser does not follow it (a
  `{{ }}` statement, a resource read's argument, the title) showed stale
  content after a pager link: the link was a change of URL state alone, which
  sets the signal and renders nothing. The page's other reads, made once per
  render, never ran again. A mutation's redirect to an address that differed
  from the one on screen only in URL state met the same shortcut: the signals
  were set, nothing was fetched, the form kept its values and no flash showed.
- A page of `ui.Worker.Network` ran twice under the built-in worker: the
  worker leaves it to the browser, which requests it again, and the navigation
  preload sent before went unused (a one-time token was used up by the
  preload). A plain `ServeMux` also serves `/clean%75p` as `/cleanup`, which
  the worker answered, and the page that resets the site hung again.
- A reactive `aria-current` binding lost its attribute to the runtime's next
  marking pass when it had found the runtime's equal mark there, and a pager
  link `?page=1` was not current on `?page=01`, `?page=` or `?page=abc`, which
  the page reads as page 1.

## What Changes

- `url-state`: render keys. A `Query` or `QueryFlag` key whose value is read
  with `Get` in a `{{ }}` statement or a component's argument outside every
  block is a render key; the generator marks it (the server writes the call as
  `templstackref.RenderKey(...)`, which adds `"render"` to the binding; a view
  passes `true` to `$.query` / `$.queryFlag`). A link, a GET form, `ui.Go`,
  `ui.Replace`, back or forward that changes a render key is an ordinary
  navigation in place to the same page; a key whose every read is followed
  stays a change of URL state alone; a navigation that changes both kinds is
  an ordinary one. `Set` of a render key writes the address and renders
  nothing, and the generator warns at it. Limits stated: a read in a block
  that stops counts as followed; a read through a `Derived` or a signal given
  to another template is not traced; a layout's statement read with a reused
  frame; a field bound to a render key leaves statement reads stale until a
  navigation. The three navigation requirements and `Back and forward fetch
  again` say "none of its render keys".
- `resources`: a second warning, for a resource read in a statement outside
  every block whose argument reads state that is not URL state.
- `page-views`: a view's `$.query` and `$.queryFlag` take the render flag and
  carry it in the binding.
- `client-navigation`: a redirect that answers a mutation (a form, a
  procedure, a shard, a refused request) is never a change of URL state alone:
  it fetches and shows its destination under both drivers. A link's pair of a
  declared `Query` key is current where the page reads the same value from the
  address as from the link; an `aria-current` a reactive binding writes is the
  application's from the binding's first run.
- `service-worker`: the navigation-preload request of a listed path is
  answered `204` before the application; the worker matches the decoded path.

## Impact

`internal/templgen/renderkeys.go`, `rx/query.go`, `rx/ref/renderkey.go`,
`browser/urlState.js`, `browser/blockIsland.js`, `browser/navigatePage.js`,
`browser/navigateApi.js`, `browser/navigateHistory.js`, `browser/current.js`,
`browser/bind.js`, `browser/workerCache.js`, `ui/serviceworker.go`; docs
`urlstate.md`, `migrationrecipes.md`, `redirects.md`, `resources.md`,
`serviceworker.md`, `currentlinks.md`. Specs `url-state`, `resources`,
`page-views`, `client-navigation`, `service-worker`. No code in this change.
