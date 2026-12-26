## Why

Every loader type-checked each dependency from source again, so each
regeneration of `templstack dev` repeated the standard library and the module
cache, whose files do not change.

## What Changes

- The process keeps the checked packages of the standard library and of the
  module cache, and every loader takes them when its own resolution of the
  package's imports gives the same packages.
- Packages of the main module and of local directories, packages given through
  an overlay or touched by an include filter, and their importers are checked
  by each load.
- A package one of whose files could not be read is not kept, and a failed
  import is tried once in a load.
- A file edited in place inside the module cache or the Go tree is not seen
  until the process ends.
- No requirement of `dev-command` changes: "Restart on change" speaks of files
  below the current directory only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: ADDED "Dependencies are type-checked once per process".

## Impact

`internal/gosrc/gosrc.go`, `internal/gosrc/shared.go`, `docs/dev.md`.
