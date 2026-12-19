## MODIFIED Requirements

### Requirement: Debounced requests
For a shard registered with `ui.Debounce(d)`, a change of a signal argument
SHALL send the request only after `d` passed without a further change of
its signal arguments, with the values current then. The signal and the
bindings that read it SHALL update at once. `Pending()` SHALL be true from
the change until the answer for the latest values is shown. `Refresh()`, a
deferred or lazy load and polling SHALL NOT wait for the delay. A change of
an argument SHALL send nothing and end a waiting delay while a request of
the instance is queued, or while the latest request sent, under way or with
its answer shown, carries the current argument values: a refresh covers the
changes of its own turn, before or after the call.

#### Scenario: Burst of keystrokes
- **WHEN** a visitor types `golang` into a field bound to the argument of a shard with a debounce of 300 ms, one key every 100 ms
- **THEN** one shard request is sent, 300 ms after the last key, carrying `golang`

#### Scenario: Spinner while typing
- **WHEN** the first key is typed
- **THEN** `results.Pending()` is true at once, and stays true until the answer for `golang` is shown

#### Scenario: Refresh skips the delay
- **WHEN** a handler runs `results.Refresh()` while a debounced change waits
- **THEN** one request is sent in the next flush and none when the delay would have ended

#### Scenario: A change and a refresh in one turn
- **WHEN** an effect or a handler sets an argument of a debounced shard and calls `results.Refresh()`, in either order
- **THEN** one request carrying the new value is sent at once, and none after the delay (`shard.refreshTurn.test.mjs`)

#### Scenario: A change after the refresh's turn
- **WHEN** a handler calls `results.Refresh()` and sets an argument in a later task
- **THEN** the refresh's request carries the old value, and one more carrying the new value follows the delay

#### Scenario: A change undone while waiting
- **WHEN** the argument changes and changes back to the values of the request last sent within the delay
- **THEN** no request is sent, and a request that failed is asked again when its values come back
