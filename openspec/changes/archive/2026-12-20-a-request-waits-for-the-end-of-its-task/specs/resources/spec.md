## MODIFIED Requirements

### Requirement: Batched resource requests
The browser SHALL send the sets of one resource name that one task wants in
one request, at most 32 sets each, more in further requests, each set once,
once the task is over: after a 0 ms timer, so that every listener of the
event that changed the arguments has run; with `ui.Debounce` it SHALL send
after the delay without a new want. Sets that no binding shows when the
request is built SHALL NOT be sent. A refresh SHALL send the sets wanted in
its update with it, the debounced ones included, and none of them again after
the delay.

#### Scenario: Twenty rows
- **WHEN** forty rows read `price.Get(ctx, row.ID)` for forty ids the page does not hold
- **THEN** two requests carry 32 and 8 sets (`browser/test/resource.test.mjs`: `twenty rows send one request of twenty sets; forty send 32 and 8`)

#### Scenario: A debounced burst
- **WHEN** a debounced resource's argument changes five times within the delay
- **THEN** one request carries the last set only (`browser/test/resource.test.mjs`: `debounce: a burst of changes sends one request with the last set, after the delay`)

#### Scenario: A change and a refresh in one turn
- **WHEN** a handler changes a debounced resource's argument and calls `Refresh()`, in either order
- **THEN** one request carries the new set at once, and none follows the delay

#### Scenario: One event, two listeners
- **WHEN** one `change` event of a field with `Bind(q)` and `on.Change(page.Set(1))` sets two arguments of a resource's read
- **THEN** one request asks for one set, `go` and `1`, and none for the set with `go` and the old page (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q) and on.Change(page.Set(1)) asks a resource for one set`)
