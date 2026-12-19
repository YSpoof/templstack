# Proposal

## Why

Tests written after three archived changes (`stored-state-handles`,
`requests-ahead-of-a-navigation`, `file-sets-content-types-and-documents`)
prove behaviour their requirements state in general words, or do not state
at all. Each is now a scenario that names the test, so a later change to the
behaviour breaks a named line of the spec.

## What Changes

No code. Scenarios added to existing requirements, their text unchanged:

- `storage-signals`: every shape of a constructor's key; `Use` twice in one
  render; the shapes of a handle's declaration the generator reads and those
  that stop the page; `Use` twice in one template; the agreement of struct
  literals by value; a handle across route trees; a handle of another module.
- `routing`: the runtime's own headers for `IsPrefetch`; every shape of
  `Sec-Purpose`.
- `application-files`: the answers of a set that carry no file have no
  policy and a 416 has it; names that only look like documents.

## Impact

`openspec/specs/storage-signals`, `routing`, `application-files`. The test
`internal/templgen/testdata/errors/storedkeyrule` (change 223b017c6) holds an
`errors` file whose text no generator message matches; it is named in no
scenario (see the report of the unit that wrote this change).
