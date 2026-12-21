# Proposal

## Why

Four commits made a page's view declare a page signal written where it is
used, and left no specification of what the view does or stops at:

- `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory` and
  `Snapshot` written inside an expression (`@Pager(Query(ctx, "page", 1))`,
  `{{ n := Query(ctx, "n", 1).Get() }}`) at page level made the page's view
  stop, though the server renders them and the generator already judged their
  render keys by the use (capability `url-state`, "Render keys"). The view now
  declares each before the statement that uses it, as a declaration
  `{{ x := Query(ctx, …) }}` would be (`internal/templgen/inlinesignal.go`,
  `hoistSignals`; `internal/transpile` `Hoisted`), where the page evaluates it
  exactly once and unconditionally.
- Where the page evaluates it not exactly once or conditionally (the right of
  `&&`/`||`, an `else if`, a `case`, a loop, a branch, a component's children,
  a shard's fallback; `bb.lazily` in `blockjs.go`, `blockmarkers.go`,
  `blockchildren.go`) the view stops, with a reason that says to declare it at
  page level (`pagestops.go`, class `query`, `storage`, `snapshot`).
- A render key is judged for an inline call as for a declared one: the
  server's mark and the view's flag agree.
- The page `/order` of the render-keys tree, which gives `Query(ctx, "step",
  1)` to a component, went from `SSR` to `SSR+CSR` in `-explain`.

## What Changes

- `page-views` ADDED "A page signal written where it is used": the declaration
  by the view, its name, the places evaluated once, the places that stop, the
  stops of a declared signal repeated inline, the translator's and the
  generation's refusals, the render keys.
- `page-views` MODIFIED "Explain lists the render keys": the scenario "A key
  given to a component, under a page the server renders" no longer says the
  verdict of `/order` is `SSR: ...`; it is `SSR+CSR` (the scenario keeps its
  name).
- `universal-rule` and `url-state` need no change: the stops are classes of the
  views, and "Render keys" already judges a call written where it is used.

## Differences from the rule sentences (the code wins)

- A signal given to a helper or held by a struct literal's field is declared
  by the view, but the view then stops as it does for the declared signal
  (`parameter p of offset of type rx.Signal[int] ...`, `composite literal of
  type ... options with the field options.Step ...`): the browser cannot hold
  a signal there. It is not an inline signal the view translates.
- The stop of an `if` or a `switch` initial statement is the translator's
  (`has an initializer the browser cannot run: calling Query is not supported
  ...`), not the inline stop; the same for a function literal.
- A conditional attribute's `Then` or `Else` stops with the inline stop when
  the signal is in a spread, and is refused at generation when it is the value
  of an attribute (`data-then={ Query(...).Get() }`).

## Not run

The coherence page `internal/coherence/pages/view/inlinequery.templ`
(`PageInlineQuery`) has not been run: no scenario cites it.

## Impact

Specification only: `internal/templgen/inlinesignal.go`, `blockjs.go`,
`blockloops.go`, `blockmarkers.go`, `blockchildren.go`, `blockraw.go`,
`pagestops.go` and `internal/transpile` (`Hoisted`) are unchanged here;
`docs/urlstate.md` and `docs/pageviews.md` already say it.
