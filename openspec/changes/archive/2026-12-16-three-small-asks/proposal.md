# Proposal

## Why

Three small gaps: a hand-written `value` beside `BindGroup` wrote the
attribute twice; an application under a nonce policy with `'strict-dynamic'`
could forget the nonce on its own module script; a project that came from
plain templ ignores `*_templ.go` in git, which this framework needs
committed.

## What Changes

- `templstack generate` refuses a `value` or `checked` attribute beside `BindGroup`.
- `ui.Script(src)` writes the module script element of one of the
  application's files, with the render's nonce.
- `templstack generate` warns once when git ignores the generated files.

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the refusal beside `BindGroup`.
- `application-files`: the script helper.
- `dev-command`: the warning of ignored output.

## Impact

`internal/templgen/rewrite.go`, `ui/script.go`, `cmd/templstack/run.go` and
`cmd/templstack/ignored.go`; `docs/templates.md`, `docs/files.md`,
`docs/dev.md`.
