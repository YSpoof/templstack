# Proposal

## Why

- A layout and its pages that share a storage signal each wrote
  `Memory(ctx, "playing", "")`: the key and the initial value typed again in
  every file, a misspelled key a second signal, an initial that drifts a page
  that renders and a page that is never rendered together.
- Package rx kept no name for a declaration written once.

## What Changes

- `rx.NewMemory(key, initial)`, `rx.NewLocal(key, initial)` and
  `rx.NewSession(key, initial)` return a `rx.Stored[T]`, declared once at
  package level. Its `Use(ctx)` is the direct declaration of that kind, key
  and initial: the same binding, the same agreement panics.
- The constructors check the key rule and the initial value's type when the
  package starts.
- The generator reads a handle of the page's own package or of another
  package of the module and writes the `b.stored` entry the direct call
  writes; the initial value is a constant or a literal built of constants,
  else a generation error.
- A handle read any other way, or `Use` inside a block, stops the page as
  the direct declaration does; a page without the runtime refuses it.
- Two handles of one kind and key are a generation error; a handle and a
  direct call of one key that disagree, anywhere in the module, are a
  generation error naming both places. Two direct calls that disagree stay
  for the render that declares both.
- No browser file changes: a handle lowers to the call the browser already
  knows.

## Capabilities

### New Capabilities

### Modified Capabilities

- `storage-signals`: six requirements added, beside those of `Memory`.

## Impact

New exported names of package `rx`: `Stored`, `NewMemory`, `NewLocal`,
`NewSession`; a package that declares one and imports `rx` with a dot gets
the collision report (`rx` `TestExportedNames`,
`internal/templgen` `TestCollisionNames`). `docs/storedstate.md` and
`docs/layouts.md` lead with the handle. Untested: see tasks.

## Untested

Built, with no test, so no scenario: a handle's key that is not a constant
string by the key rule is a generation error at the use
(`internal/templgen/storedhandle.go`, `storedKeyRule`); a handle the
generator cannot read (assigned elsewhere, declared in `init`, not made by a
constructor call of two arguments) stops the page (`stopStoredRead`).
