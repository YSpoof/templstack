# Proposal

## Why

Back and forward fetch the page again, so its state starts fresh
(`client-navigation`, "Back and forward fetch again"). A visitor who wrote
half a comment, followed a link and came back finds the box empty; the
leave guard of `add-navigation-hooks` cannot stop every back (History
driver, non-cancelable traversals). A full document load in a browser keeps
form input through its back-forward cache; navigation in place loses it.

## What Changes

- `{{ draft := Snapshot(ctx, "draft", "") }}` declares a signal, used like a
  signal of `State`, whose value is kept with the history entry: when the
  visitor leaves the page (in place or by a document unload), its value is
  stored for the entry; coming back to that entry by back or forward
  restores it. A fresh visit (a link, a reload) starts from the server's
  value.
- Storage is `sessionStorage`, one record per entry, keyed by the entry's
  key (the Navigation API's entry key, the History driver's own mark), for
  both drivers. Records hold the build, the entry's URL and the encoded
  values; on restore everything is decoded as strictly as a server payload,
  and anything that does not fit is ignored.
- Limits: 64 KiB per record, 50 records, the oldest dropped; without
  `sessionStorage` the values are kept in memory for the document's life.
- Any value type the codec carries (scalars, structs, slices). Keys follow
  the rule of `add-url-state`; one per page render; not in a shard's own
  render.

Not in this change: restoring after a reload, keeping state across tabs or
sessions (`localStorage`), snapshots of the scroll position of inner
elements, snapshots chosen at run time.

## Capabilities

### New Capabilities

- `snapshots`: declaring snapshot state, when values are stored and
  restored, storage per entry, strict decoding, limits.

### Modified Capabilities

None. "Back and forward fetch again" stays true: the page is fetched and
rendered fresh; only declared snapshot values are set afterwards.

## Impact

- Code: `rx` (new `snapshot.go`), `internal/render/payload.go` (the binding
  `["s", KEY]`), `internal/templgen` (`check.go`, `shards.go`), `browser` (new `snapshot.js`; `navigatePage.js`, `navigateApi.js`,
`navigateHistory.js`; the bindings are `add-url-state`'s, kind `s`), tables `names.json` (`stateKeys`,
  from `add-url-state`), `markers.json` (`signalBindings`), new
  `browser/testdata/snapshots.json` (record forms, JavaScript),
  `examples/snapshots` (a comment box, server tests), a browser test of its
own in `browser/`.
- Docs: `docs/reactivity.md`, `docs/navigation.md`, `docs/security.md`
  (what is stored, where, and that a password field must not be a snapshot),
  `docs/reference.md`.
- Compatibility: additive.
