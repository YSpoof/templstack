## Why

A tree of pages that lacks its `app.templ` generated in silence, or failed
with nothing but the undefined `Handler` of the program that serves it.
Nothing named the missing file.

## What Changes

- `templstack generate` warns at the first `//templstack:page` template of
  each topmost directory that has a page and no `app.templ` in it or above it
  within its module. The message names the page, the directory and what to do.
  The exit status does not change.
- A page the program mounts itself with `ui.Page` needs no mark, and without
  it there is no warning.
- An `app.templ` that is a symbolic link to nothing now makes its directory a
  root, so it gets the error of a linked `app.templ` also for
  `generate DIRECTORY` below it, which exited 0 before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: ADDED "A page in no route tree is warned of". "A linked
  app.templ is an error" keeps its text, which already covers a link to
  nothing.

## Impact

`cmd/templstack` (`orphans.go`, `run.go`, `daisyui.go`) and `internal/templgen`
(`firstpage.go`, `names.go`, `routes.go`, `guards.go`, `ownfiles.go`);
`docs/dev.md` and `docs/routing.md`. Standard error gains the warning. A
directory whose `app.templ` is a symbolic link is refused before generation,
also when a tree around it or a directory below it was given, and
`templstack daisyui` refuses such a root: both wrote files before.
