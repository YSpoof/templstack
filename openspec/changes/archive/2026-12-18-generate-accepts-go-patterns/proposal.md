# Proposal

## Why

The docs, the panic messages and the upgrade notice tell people to run
`templstack generate ./...`, which failed at a module root with
`lstat <dir>/...: no such file or directory`: each argument was taken as a
directory name. A directory already stands for it and everything below it;
`./...` is the go command's spelling of the same.

## What Changes

- An argument that is `...` or ends in `/...` names its directory: `./...`
  and `...` are `.`, `internal/web/...` is `internal/web`; with `-explain`,
  `-explain=all` and `-mark` too.
- `...` anywhere else in an argument is wrong usage (exit status 2, nothing
  generated), refused with what is accepted.
- Overlapping arguments (`. internal/web`, `./... internal/web/...`) generate
  each package once, as before.

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the arguments of `templstack generate`.

## Impact

`cmd/templstack/run.go`, `cmd/templstack/main.go`; `docs/dev.md`.
`templstack dev` takes a package for the go command and always generates
from the current directory: unchanged.
