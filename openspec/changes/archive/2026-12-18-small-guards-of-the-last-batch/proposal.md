# Proposal

## Why

Three small guards were built in one batch without a change: the generator
did not warn of an ARIA state written bare or as a bool in a
`templ.Attributes` literal, a test could not assert what one hook of a
direct upload answers for a viewer it refuses, and a second `ui.ErrorPage`
call for one request wrote a second page.

## What Changes

- The generator warns at a bare `aria-NAME` attribute and at a
  `templ.Attributes{"aria-NAME": bool}` literal in a spread or a component
  call (three messages); a variable or a function's result is not read.
- `uitest.Client.DirectHook(page, form, hook, body)` answers one hook
  request of a direct upload whatever the status.
- A second `ui.ErrorPage` call for one request writes nothing and logs one
  warning.

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the ARIA requirement; its "not warned" limits change.
- `test-helpers`: `DirectHook`.
- `routing`: the requirement "A middleware answers with the error page"; its
  misuse scenario changes.

## Impact

`internal/templgen/ariastates.go`, `internal/templgen/check.go`;
`ui/uitest/directhook.go`; `ui/errorpage.go`; `docs/templates.md`.
