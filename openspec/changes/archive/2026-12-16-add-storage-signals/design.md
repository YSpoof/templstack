# Design

## Context

`Query` is the model: a signal of the render whose entries in the signal
table carry a fourth member, the binding (`["q", KEY, INITIAL]`), which the
browser routes to `urlState.js`. Snapshots use the same slot (`["s", KEY]`).
Storage signals are a third use of it.

## Decisions

- **API.** `LocalStorage[T any](ctx, key, initial) Signal[T]` and
  `SessionStorage`, in `rx/storage.go`. No `Clear()`, no `Loaded()`: the
  transpiler needs no change. `Set(initial)` removes the key, as with
  `Query`; "absent" and "stored empty" are one state.
- **Server.** Storage builds its signal from `render.NextState` itself,
  not through `State`, so it is neither held (`HoldState`) nor taken from a
  request (`Restored`). `render.ValidStorageKey`,
  `render.StorageSignature` (descriptor and encoded initial, refused over
  `StoredBytes`) and `rc.DeclareStorage(kind, key, sig)` (a new map beside
  `stateKeys`) live in `internal/render/storage.go`. Payload code is
  unchanged: `BindingOf` is generic.
- **Wire.** `[ID, TYPE, INITIAL, [KIND, KEY]]`, `KIND` `"l"` or `"t"`. The
  server's value of a storage signal is always `initial`, so the binding
  carries no separate initial. A shard argument rebuilt from a request has
  no binding: `[ID, TYPE, VALUE]`.
- **Browser.** New `storageState.js`. Per page (keyed by `ctx.page`), one
  entry per `AREA KEY`: the storage signal, its type and initial text. The
  per-declaration signal `decodeSignal` creates stays in `ctx.signals`
  holding `initial`, never replaced: mapping the ID to the storage signal
  there would make a shard answer's redeclaration logic see a changed value,
  keep it, and ask again without end. A `WeakMap` `storedOf` maps each
  per-declaration signal to the storage signal, and `decodeSignal` returns
  `storedOf.get(s) ?? s` on every path. A shard argument is sent under its
  entry's own identity, not the storage signal's (the first declaration's). The first declaration reads storage
  synchronously, creates the storage signal with the stored value (with
  `signalInfo` of the declaring ID), marks it (`storedState` in
  `reactive.js`) and starts the write effect on the page owner, first run
  skipped. `readsKept` returns true when a binding read a marked signal, so
  such bindings write on their first run.
- **Storage access.** Per window and area: the real storage after a probe
  read, or a memory map once access throws or a write is refused (reported
  once), as `snapshot.js` does for snapshots.
- **Events.** `storage` (same area object and key; `key === null` resets
  the area) and `pageshow` with `persisted` (every key read again) set the
  signal after updating the last text, so the write effect writes nothing.
- **Shards.** `scopedSignals` skips per-declaration copies. `placeShardAs`
  refuses `Component` with a storage-signal argument, and a storage signal
  declared inside a shard passed on during a render again.
- **Anti-flash.** `data-templstack-stored` on `<html>` right after every
  `start()`: a navigation's swap copies the html element's attributes from
  the new page, which removes it, in the same task. Application CSS hides
  what would flash until then.
- **Server writes.** `Signal.Set` panics for a storage signal on the server:
  the entry would carry the new value as INITIAL, while the signature was
  checked against the declared one.

## Risks

- A changed struct type resets stored values (strict decoding): documented.
- Structure (`if`, `for`) outside shards that reads a storage signal stays
  as rendered with `initial`, as for `State`: documented.
- The pagetest client cannot seed storage: follow-up.
