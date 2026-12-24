## Why

The server has no store and shows no optimistic value, so a `Set` of stored
state or a `SetOptimistic` that ran while a template rendered failed only as a
panic of that render, though generation already followed such calls for URL
state.

## What Changes

- **BREAKING** `templstack generate` refuses a `Set` of stored state
  (`LocalStorage`, `SessionStorage`, `Memory`, a handle's `Use`) that runs
  while a template renders, followed as a `Set` of URL state is, into the
  other packages of the run too.
- **BREAKING** It refuses a `SetOptimistic` of any signal that runs while a
  template renders, where it is written.
- A call that gives stored state to a setter no longer counts as checked, so
  the setter's warning stands where the call is not judged; the warning names
  stored state.
- A handler and an `Effect`'s function set both freely. What generation cannot
  follow still panics on the server.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`: ADDED "No template sets stored state while it renders" and "No
  template sets an optimistic value while it renders"; MODIFIED "The generator
  warns of an exported component that sets its parameter", and one sentence
  each of "No template sets URL state while it renders" and "A shard does not
  set its arguments while it renders", which would else contradict the two.
- `storage-signals`: MODIFIED "The server does not write storage".

## Impact

`internal/templgen/urlstateset.go`, `internal/templgen/setcallers.go`,
`internal/templgen/urlstateread.go`, `docs/storedstate.md` ("Writing"),
`docs/expressions.md` ("Statements in templates").
