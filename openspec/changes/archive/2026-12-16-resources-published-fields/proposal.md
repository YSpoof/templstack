# Proposal

## Why

The audit of resources found that a consumer read publishes its whole
result silently, and that a mutation refreshing a shard and a resource
together threw away the results the shard's fresh content carried.

## What Changes

- The generator warns when a followed resource's result holds an exported
  field the file never reads.
- A mutation refreshes its resources before it settles its shards, and a
  rider's content fills the cache with the stamp taken then.
- Smaller fixes: handler literals inside on.Window and on.Document, the
  wait warning after its own remedy, the Go table reader's comparison of
  arguments.

## Capabilities

### New Capabilities

### Modified Capabilities

- `resources`: two requirements added.

## Impact

`internal/templgen`, `internal/render/tableread.go`, `browser/procedure.js`,
`browser/form.js`, `browser/shardRefresh.js`, `browser/shardSend.js`,
`docs/resources.md`.
