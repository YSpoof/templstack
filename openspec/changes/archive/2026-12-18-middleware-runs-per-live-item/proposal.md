# Proposal

## Why

The requirement on how often a middleware runs named the items of a live
connection by one kind only, and said nothing of an update of its names, while
the code and `docs/middleware.md` run the chains once per live item (a live
shard, a live resource, a server event) at a connect and at each update of its
names.

## What Changes

- The requirement says a live connection and each update of its names run the
  middleware once per live shard, live resource and server event it lists.
- A scenario for the update, proved by a new test.

## Capabilities

### Modified Capabilities

- `resources`.

## Impact

`ui/middlewareruns_names_test.go` is new. No code changes.
