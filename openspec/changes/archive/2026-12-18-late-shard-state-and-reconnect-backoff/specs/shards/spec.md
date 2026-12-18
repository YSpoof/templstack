## ADDED Requirements

### Requirement: Request state bound after it moved
A binding that reads the page's state of a form, a procedure or a shard
(pending, failure, errors) and whose first run comes after that state left its
value at rest SHALL write on its first run and show the current state, wherever
it stands: after a deferred shard or a view's island whose load started first,
or in a block that opens after a load, a failed load or a refresh. At rest the
first run SHALL change nothing. The state of a shard SHALL be per page and per
shard name: with two placements of one shard, `Pending()` SHALL be true while
either loads and `Failed()` SHALL be the last failure.

#### Scenario: Placed after an island whose load started
- **WHEN** a view's two placements of `app.cards` are loading and a `Pending()` of the handle binds after them, then a block that reads it opens, and the first load fails and then the second
- **THEN** both show `busy` until the second load ends, `Failed()` shows `status 500` from the first failure, and both show `idle` after the second (`browser` `blockIsland.lateState.test.mjs`: `a Pending() bound after its island's load started shows busy, then idle when the loads end`)

#### Scenario: After a deferred shard on a server page
- **WHEN** a server-rendered page's `Pending()` stands after a deferred shard whose request is under way
- **THEN** it shows `busy` until the answer is applied, then `idle` (`browser` `blockIsland.lateState.test.mjs`: `on a server page, a Pending() after a deferred shard shows busy while it loads`)

#### Scenario: A block that opens after a load or a refresh
- **WHEN** a block reading `Pending()` and `Failed()` opens after the island loaded, after a failed load, or while a refresh runs
- **THEN** it shows `idle` and an empty failure, `idle` and the failure, or `busy` and then `idle` when the refresh ends (`browser` `blockIsland.lateState.test.mjs`: `a block that opens after the island loaded shows idle; a refresh then turns it busy and back`, `a block that opens after a failed load shows Failed() and idle`, `a block that opens after a refresh started shows busy, then idle when it ends`)
