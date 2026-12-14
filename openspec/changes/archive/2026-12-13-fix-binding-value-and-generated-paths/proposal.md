## Why

Two reported defects: `Bind` wrote a `value` attribute on every element, so a
`select` got an attribute it does not have and an `input` that writes its own
`value` got two; and generated files named the template by its base name in
templ's run-time errors, where `templ generate` names it by its path from the
root it runs at, so files in nested directories were not byte-for-byte equal
to templ's. Four documentation gaps, and four routing questions the docs did
not answer, came with them.

## What Changes

- The generator writes the binding marker alone (no `value`) for `Bind` on a
  `select` and on an `input` with its own unconditional `value` attribute, as
  it already did on a `textarea`, and (no second `checked`) on a checkbox with
  its own unconditional `checked`. Elsewhere a `bool` signal keeps `checked`.
- Generated files name the template, in templ's run-time errors, by its path
  relative to the root of its module, as `templ generate` run there does. The
  name does not depend on the directories `templstack generate` is given.
  Committed generated files and golden files change in that name only, except
  `examples/fields/app_templ.go`, whose select also moves from `BindRef` to
  `BindContentRef`, and `internal/templgen/pagetest/fields_templ.go`, new.
- Docs: the complete list of calls the translator accepts
  (`docs/expressions.md`); installing the command with `go get -tool`
  (README, `docs/dev.md`); the Windows cross-build statement; mounting
  `Handler()` beside other routes and handing dependencies through the
  request's context (`docs/routing.md`, checked against a generated handler
  by `TestOuterContext` and `golden/realctx`).
- Routing docs, each proved by a golden case or handler test: underscores in
  directory names, a handler in `index.go`, a handler file beside a directory
  of the same name with its conflict rule (`testdata/errors/besidepage`,
  `besidemethod`), and `int64` at the boundaries (path parameters, form
  fields, procedure arguments).
- Docs: what a page's own script dispatches after it writes a bound field,
  per control kind and with `Lazy`, and that a write from the signal
  dispatches no event (`docs/templates.md`, checked by
  `browser/runtime.model.script.test.mjs`).

## Capabilities

### New Capabilities

### Modified Capabilities

- `client-reactivity`: new requirements: no `value` attribute on a bound
  `select` or an `input` with its own `value`, no second `checked`, only where
  `Bind` is spread on the element; "Marker calls outside templates" names the
  elements `ref.BindContentRef` is for.
- `templ-integration`: byte-for-byte equality with `templ generate` run at the
  module's root, nested directories included.

## Impact

- `internal/templgen/rewrite.go`, `internal/templgen/check.go`,
  `internal/templgen/templgen.go`, `rx/ref/bind.go`.
- Generated `*_templ.go` files under `examples/` and `internal/integration/`,
  and golden files under `internal/templgen/testdata/golden/`, change their
  `FileName` strings. Exceptions: `examples/fields/app_templ.go` also writes
  `BindContentRef` for its select; `internal/templgen/pagetest/fields_templ.go`
  is new.
- Test trees: `internal/routes/testdata/golden/beside`, `realctx`, new
  directories in `golden/endpoints`, and `testdata/errors/besidepage`,
  `besidemethod`.
- Docs only otherwise; no API change, no new dependency.
