## Why

A layout cannot hand a page its signal, so a layout's search box and the list
a page filters by the same `?q=` could not share a key: both declare it, and
one render declares a key once. The way out was another key or no layout box.
Handles of storage signals (`rx.NewMemoryState`, `NewLocalState`,
`NewSessionState`) already give a layout and its pages one signal; URL state and
snapshots had none.

## What Changes

- `rx.NewQueryState(key, initial)`, `rx.NewQueryFlagState(key)` and
  `rx.NewSnapshotState(key, initial)` return a `QueryHandle[T]` or a
  `SnapshotHandle[T]`, declared once at package level (a key outside the key
  rule panics when the package starts); `H.Use(ctx)` declares what `Query`,
  `QueryFlag` or `Snapshot` declares.
- Every `Use` of one handle in a render is the key's one declaration, in a
  layout, pages, error pages, inner layouts and components, also twice in one
  template: the server starts each from the same request, the browser binds
  them all to one signal that any of them reads and sets, the address is
  written once per change, the signal lives as long as any declaration, and
  the key renders a page's view again when a live declaration asks for it.
- A handle shares a key only with itself: a direct call beside a handle of the
  key, two direct calls, or two handles of one key in one render panic, and the
  message names the handle as the way to share; generation refuses the same
  (also two handles of one key anywhere in a program, at their declarations),
  and the browser refuses the second binding with a message.
- `url-state` MODIFIED "A page and its layouts declare a key once between
  them": the error of a layout and page clash ends with the handle hint
  instead of "declare it in one of the two", and two `Use`s of one handle are
  not a clash. Starts from the version of the change
  `a-layouts-late-key-under-a-page-that-ends-is-not-refused`, which modifies the
  same requirement: archive that change first.
- `url-state` MODIFIED "A return that may run, between declarations" (the
  message of its first scenario, from the same change's version), "Keys of URL
  state" (the message, a handle's `Use`s are one declaration) and "URL state in
  the page is checked strictly" (a second binding of a key is refused unless
  both are a handle's).
- `url-state` ADDED "A layout and its pages share a key through one handle",
  "A handle's declarations are one signal in the browser" (the wire word
  `shared`, after `flag` and before `render`) and "The generator reads a
  handle".
- A URL-state binding that joins a key's entry gives it the joining markup's
  value (the address's) at bind time, so no shard of the new region asks again; a
  snapshot's joining binding writes on its first run where the entry's value
  differs: a page reached in place shows the shared value.
- Back and Forward in place set every live snapshot to what a document load of
  the entry shows, the initial value where the entry has no record of it.
- Two handles of one key panic on the server asking for one handle; a `Use` on a
  handle the generator cannot read (an inline constructor, a local variable, a
  struct field, a function's result) is refused at generation, as is a `Use` in a
  shard.
- `url-state` ADDED "The generator warns of a layout's change to a key a
  template inside it reads": a layout's `Set` of a handle's key or `Bind` of it to
  a field warns for each template inside it that reads the key as a render key.
- `snapshots` MODIFIED "Declaring snapshot state" and "Snapshot bindings are
  checked strictly": the handle of a snapshot; MODIFIED "Values restored on back
  and forward": a traversal in place restores a layout's snapshots too; ADDED
  "A layout's snapshot across navigations in place".

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`, `snapshots`.

## Impact

`rx/statehandle.go`, `rx/query.go` (`urlState`, `pageState`), `rx/snapshot.go`,
`internal/render/query.go` (`DeclareStateBy`), `internal/render/context.go`;
`internal/templgen/storedhandle.go` (`handleUse`), `keytree.go`
(`layoutKeys`), `keytwice.go` (`shareHint`), `registries.go`, `renderkeys.go`,
`pagestate.go`, `renderkeyrewrite.go`, `query.go`, `statekeys.go`;
`browser/urlState.js` (`bindSignal`, `sharedOf`, `writeBack`, `release`),
`browser/blockIsland.js`, `browser/expr.js`; docs `docs/urlstate.md`,
`docs/layouts.md`, `docs/reactivity.md`, `docs/storedstate.md`,
`docs/packages.md`; `examples/page_modes` (`list.templ`, `app.templ`,
`plain.templ`). Specification only: no code is changed here.
