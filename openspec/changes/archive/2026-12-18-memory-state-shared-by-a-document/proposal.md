# Proposal

## Why

- A layout stays on screen across the navigations the browser renders and
  holds client-only state (the track that plays, a sidebar's open flag), but a
  universal page had no way to read a signal its layout declared: `LiveState`
  declared again is another signal, and a context value or a package variable
  stops the page.
- The documented way, `LocalStorage` or `SessionStorage` under one key in the
  layout and in the page, persists the value, which state such as "now
  playing" must not.

## What Changes

- `rx.Memory(ctx, key, initial)`, a third kind beside `LocalStorage` and
  `SessionStorage`, with their call, key rule, types, limits and handlers, of
  binding kind `m`, that keeps its value in no storage: one signal per key for
  the document, shared by every layout, page and component that declares it,
  until the document loads again.
- The generator accepts it wherever it accepts the storage kinds; a csr=false
  page refuses it; a shard takes it as an argument only when deferred.

## Impact

A new exported name of package `rx`, `Memory`: a package that declares
`Memory` and imports `rx` with a dot gets the collision report. No repository
package does. `docs/layouts.md` recommends `Memory` for client-only state a
layout and its pages share.
