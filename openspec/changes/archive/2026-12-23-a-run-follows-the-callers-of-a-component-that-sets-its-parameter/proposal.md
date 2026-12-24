## Why

The check of a `Set` while a template renders stopped at the package: a caller
in another package that gave URL state, or a shard's argument, failed only at
run time, and every exported component that set its parameter warned, also one
whose callers, all in the same module, gave a `State` to tell later components
what it shows.

## What Changes

- One run of `templstack generate` follows a signal parameter that a component
  or a Go function sets into the packages that call it, a package of the module
  it was not given included: URL state or a shard's
  argument given there, a `NewShard` of such a component included, is refused
  at the call; a `State` is fine; a caller that passes its own parameter on is
  judged at its own calls.
- The warning of an exported component that sets its parameter is printed at
  the end of the run, only for a package the run was given, and left out only
  where other packages of the run call it and each call gives a signal followed
  to where it is made and is no URL state; a setter held as a value, or a call
  read before its callee's package, keeps it; the text says when it is left
  out. A run with a failed package prints none.
- **BREAKING** A `Set` of URL state, or a call that gives it to a setter, is
  refused in every Go function of a package that holds templates, whatever it
  returns.
- A shard of an instance of a generic component is refused as one of the
  component is.
- A component that sets a `State` it is given, for those rendered after it to
  read, is a documented pattern.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`: ADDED "A run follows a signal parameter into the other packages
  it generates"; MODIFIED "No template sets URL state while it renders", "The
  generator warns of an exported component that sets its parameter" and "A
  shard does not set its arguments while it renders".

## Impact

`internal/templgen/setcallers.go`, `internal/templgen/urlstateset.go`,
`internal/templgen/templgen.go`, `internal/templgen/routes.go`,
`internal/templgen/blockisland.go`,
`internal/templgen/foreign.go`, `internal/templgen/pagestops.go`,
`cmd/templstack/run.go`, `docs/expressions.md` ("Statements in templates",
"Telling a later component while rendering"), `docs/reactivity.md`,
`docs/urlstate.md`.
