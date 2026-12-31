# Proposal

## Why

- State that every open tab shows (a cart's count) and work that one tab does
  for all had no support: each application built its own on `storage` events,
  which are durable, carry strings only and give no election.
- The browser has the two parts, `BroadcastChannel` and Web Locks, but a
  cached page loses messages, a held lock can keep a page out of the
  back-forward cache, and plain HTTP outside localhost has no locks.

## What Changes

- `rx.Broadcast(ctx, key, initial)`, binding kind `b`: `Memory` shared by every
  open tab of the origin. Each value carries a clock (counter, tab id); a tab
  asks the others for what it does not know. `rx.NewBroadcastState` is its
  handle.
- `rx.Leader(ctx, name)`, binding kind `e`: a read-only bool, true in one tab
  per name while a page on screen declares it, over Web Locks. Without locks
  every tab leads.
- Two base modules of the runtime, `browser/tabChannel.js` and
  `browser/tabLock.js`, specified as the capability `browser-tabs`.
- The generator, shards and `csr=false` treat both as the storage kinds, and
  the generator refuses every write of a leader signal.

## Impact

- New exported names of package `rx`: `Broadcast`, `Leader`,
  `NewBroadcastState`. A package that declares one of them and imports `rx` with
  a dot gets the collision report.
- No generated code changes for applications that do not use the new names.
- The runtime loads `tabState.js`, `tabChannel.js` and `tabLock.js` on every
  page that loads it; a page that declares neither signal opens no channel and
  asks for no lock through them.
- A `<details>` bound to a signal that refuses the visitor's write is put back.
- The generator's warning for an exported component that sets its parameter
  names a leader signal among what a caller may give.
- `examples/stored` gains a page `/tabs`.
- The message of a shard that refuses a storage signal now names `Broadcast`
  and `Leader` too.
