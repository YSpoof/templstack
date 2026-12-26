## 1. A slot for each written call

Every Go test named is in `internal/templgen`.

- [x] 1.1 Two branches, a call gone, a body, a value handed on (`TestHiddenStateSlots`: "a first call gone", "held in the body of a call", "held in the body of a value", "handed on")
- [x] 1.2 A local, a parameter and a field (`TestStateSlotsAsBeforeEffects`: "value in two branches", "local with an Effect", "parameter", "field")
- [x] 1.3 Another package: form, fingerprint, calls (`TestHiddenStateOfPackages`)
- [x] 1.4 An `Effect` changes no slot (`TestStateSlotsAsBeforeEffects`, `TestStateSlotsOfChildrenAndPackages`)

## 2. Rows

- [x] 2.1 By the row's key (`TestHiddenStateSlots`: "a keyed first row gone", "a first row gone, keyed by its call"; `TestStateSlotsAsBeforeEffects`: "value in a loop", "value with an Effect in keyed rows")
- [x] 2.2 Else by index, without a warning (`TestHiddenStateSlots`: "an unkeyed first row gone", "a key that cannot be expressed")
- [x] 2.3 A key through a call's arguments and a local; a value held in a local by index; nested loops (`TestHiddenStateSlots`: "a row given a component in a struct", "a row given a function", "a row keyed by a local", "a row that is a local", "keyed rows in unkeyed rows")
- [x] 2.4 The browser adopts the server's identities and keeps each slot (`internal/coherence/blocks` `TestSiblingSteps`: "HiddenBranches", "HiddenRows")

## 3. Nothing stops

- [x] 3.1 Shard, row and page's view (`TestHiddenStateStopsNothing`)
- [x] 3.2 A stale package is the builder's error alone (`TestForeignStaleValue`)

## 4. Docs

- [x] 4.1 `docs/structure.md`, "State in a body": no test, read against the code
