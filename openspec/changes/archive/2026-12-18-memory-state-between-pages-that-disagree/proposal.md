# Proposal

## Why

`Memory` was built (change `memory-state-shared-by-a-document`) with the
storage kinds' limits and a value kept by its text. A review found where
pages of one document that declare one key differently lose or show wrong
state, and the tests that fill the gaps were written without a change:

- a value equal to the setting page's initial was not kept, so another page
  of another initial showed its own;
- a value set by a declaration of one type was read as text by a declaration
  of another;
- a value longer than the storage areas' quota was refused and reported,
  though memory has no quota to protect.

## What Changes

- Memory keeps the current value once set, also one equal to the setting
  page's initial.
- A kept entry carries the type of the declaration that set it: a declaration
  of another type reads its own initial, and its first `Set` replaces the
  entry.
- Memory has no length limit and reports none; the limit is the storage
  areas' only.
- A computed key is allowed; the document keeps every key set until it loads
  again, so computed keys grow it.
- Tests pin what the browser does with a signal only one page declares, a
  struct, a slice, a Derived over Memory, two windows, and what the Go side
  does with keys, disagreeing declarations, types outside the reactive
  vocabulary and a csr=false page.

## Capabilities

### New Capabilities

### Modified Capabilities

- `storage-signals`: the requirements "Declaring memory signals", "Memory in
  the generator" and "Kept until the document loads again"; three added.

## Impact

`browser/storageState.js`; `docs/storedstate.md`. Tests:
`browser/test/memoryKept.test.mjs`, `browser/test/memoryState.more.test.mjs`,
`rx/storagememory_test.go`, `internal/templgen/memorykeysmore_test.go`,
`internal/templgen/memorynojs_test.go`.
