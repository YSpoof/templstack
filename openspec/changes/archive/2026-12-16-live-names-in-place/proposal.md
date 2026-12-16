# Proposal

## Why

Layouts stay on screen across a navigation, but when the two pages' regions
name other live shards or server events the runtime made the live
connection anew: a layout's restarting stream started again from its first
value, `data-templstack-live` blinked `connecting`, and events for the
layout's handlers were lost in the gap.

## What Changes

- `POST /_templstack/live/names` with the connection's id and its whole new
  set of names: checked as at the connection's start, bound to its session,
  one at a time per connection (409 otherwise).
- The connection's goroutine swaps its names between two frames and writes
  `["names", SHARDS, EVENTS, BOUND]` there; names in both sets keep their
  registration; attached streams keep their runs.
- The browser sends one update at a time, then the latest names; any other
  answer, or none, makes the connection anew; a names frame it did not ask
  for ends the connection as lost.

## Capabilities

### Modified Capabilities

- `live-shards`, `server-events`, `browser-runtime`, `client-navigation`.
