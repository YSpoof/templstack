# Proposal

## Why

A shard left at its zero value (an options field a caller leaves out)
reads at rest and acts alike on both sides (`zero-handles-read-alike`), but
placing one in a template, `rows.Component()`, died with a nil dereference
that named nothing.

## What Changes

- Placing a zero shard, with `Component`, `Component1`, `Defer` or `Lazy`,
  fails the render with an error that names the mistake: `ui: a zero ui.Shard
  was placed: an options field or a variable left unset; assign it with
  ui.Shard0 to ui.Shard3 first` (`ui/shard.go` `placeShardAs`).

## Impact

`ui/shard.go`; test `ui/zeroshardplaced_test.go`.
