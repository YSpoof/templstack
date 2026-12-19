# Proposal

## Why

Templates import package `rx` with a dot, so every exported name of `rx` is
a name a package with templates cannot declare. The names `stored-state-handles`
added are likely in an application: its first adopter declared
`var Stored = rx.NewLocal(...)` and clashed with the type `rx.Stored`, and
`NewSession` is the usual name of an application's own constructor, in an
auth package with templates. The type is almost never written (the
constructors infer it), and the constructors are written once per handle.

## What Changes

- **BREAKING** The type `rx.Stored[T]` is `rx.StoredHandle[T]`; no alias,
  which would keep the clash.
- **BREAKING** The constructors `rx.NewMemory`, `rx.NewLocal` and
  `rx.NewSession` are `rx.NewMemoryState`, `rx.NewLocalState` and
  `rx.NewSessionState`: they keep the `New` of a constructor and say they
  make shared state, `var Playing = rx.NewMemoryState("playing", "")`. No
  aliases.
- The generator recognises a handle by the new names; its messages and a
  constructor's panics name them.

## Impact

`rx`, `internal/templgen`, the coherence tree's handles, the dot-import name
list of `docs/templates.md`, `docs/storedstate.md`, `docs/layouts.md`,
`docs/reference.md`; specs `storage-signals` and `expression-translation`.
Applications rename their handles' constructors (published one day before).
