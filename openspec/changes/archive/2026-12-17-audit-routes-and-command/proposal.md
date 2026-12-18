# Proposal

## Why

The audit of the route generator and of the command found places where the
generated handler or the command did what its documentation did not promise,
each with a test written for the finding. None had a requirement:

- an unknown path got its error pages from one switch and its middleware from
  another, which disagreed beside a parameter directory: a visitor a guard
  refused read the guarded directory's layout and error page;
- two directories with one URL (`my_admin` and `my-admin`) and different
  middleware answered an unknown path with the middleware of the one whose
  name sorts first;
- the name of a page's or an endpoint's file was not checked when no URL
  segment came of it, and a directory parameter's type kept the word written
  (`int/**/`) instead of the expression parsed;
- `templstack generate -json` alone generated, printed no JSON and exited 0;
- a linked `app.templ` made its directory a route tree with no handler and no
  check of the universal rule, with exit status 0;
- names, reasons and compiler messages reached the terminal with their control
  characters;
- a named pipe or a device at a generated file's name was read, and the read
  never ended.

## What Changes

- Routing: an unknown path is served by one directory, chosen as the mux
  chooses (a literal segment before a parameter at the first segment where two
  differ, else the deeper directory first), for its error page and for its
  middleware alike. Directories with one URL and other middleware are an
  error. The whole name of a page's or endpoint's file is checked. A
  directory parameter's type is the expression parsed.
- Command: `-json` without `-explain=all` is usage (exit status 2, nothing
  generated). A linked `app.templ` is an error (exit status 1). Control
  characters of names, reasons and messages are printed as text. Only a regular
  file is read at a generated file's name, by the write phase and by the
  generator.

## Capabilities

### Modified Capabilities

- `routing`: the directory of an unknown path, directories with one URL, file
  names, directory parameter types.
- `templ-integration`: the command's usage, linked root files, printed
  control characters, irregular files.

## Impact

`internal/routes` (`emit_error.go`, `check.go`, `discover.go`),
`cmd/templstack` (`run.go`, `plain.go`, `dev.go`), `internal/templgen`
(`routes.go`, `templgen.go`). Docs: `docs/routing.md`, `docs/cli.md` as the
audit commits wrote them.
