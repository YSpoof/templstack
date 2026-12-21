## ADDED Requirements

### Requirement: A procedure declares its time limit
`ui.NewProc0` to `ui.NewProc3` SHALL take an optional `ui.TimeLimit(d)` among
their options, in any position beside the call policy and `ui.Refreshes`. It
SHALL set how long the browser waits for the answer of one call of the
procedure, in whole milliseconds, rounded down. `ui.TimeLimit(ui.NoLimit)`
SHALL lift the limit; `ui.NoLimit` is an untyped `-1`, so
`ui.TimeLimit(-1 * time.Nanosecond)` is the same value. A duration below 1 ms
or negative other than `ui.NoLimit`, a duration above 2^31-1 ms, and more than
one `ui.TimeLimit` in one declaration SHALL panic at start-up with a message
naming the procedure, and the procedure SHALL NOT be registered. The server
SHALL enforce no limit of its own.

#### Scenario: Declared with a limit
- **WHEN** a package declares `ui.NewProc0("uiTimeLimitTest.minute", fn, ui.TimeLimit(3*time.Minute))`, one with `Drop, ui.TimeLimit(ui.NoLimit)` and one with `ui.TimeLimit(1500*time.Microsecond)`
- **THEN** the program starts and the limits travel as `180000`, `-1` and `1` milliseconds (`ui` `TestTimeLimitInPayload`)

#### Scenario: No limit as a duration
- **WHEN** `ui.TimeLimit(-1 * time.Nanosecond)` is compared with `ui.TimeLimit(ui.NoLimit)`
- **THEN** they are equal (`ui` `TestTimeLimitInPayload`)

#### Scenario: Out of range
- **WHEN** a procedure is declared with `ui.TimeLimit(0)`, `ui.TimeLimit(time.Millisecond - 1)`, `ui.TimeLimit(-time.Second)` or a limit one millisecond above 2^31-1 ms
- **THEN** the program panics while starting, naming the procedure and the limit (for `0`: `ui.TimeLimit(0s) is out of range`, `from 1ms to 596h31m23.647s`, `ui.NoLimit`), and nothing is registered (`ui` `TestTimeLimitRefused`)

#### Scenario: Two limits
- **WHEN** a procedure is declared with `ui.TimeLimit(time.Second), ui.Drop, ui.TimeLimit(time.Minute)`
- **THEN** the program panics while starting with `is declared with 2 ui.TimeLimit; give at most one`, naming the procedure (`ui` `TestTimeLimitRefused`)

#### Scenario: Exported names
- **WHEN** the exported names of `ui` are listed
- **THEN** `TimeLimit` and `NoLimit` are among them (`ui` `TestExportedNames`)

### Requirement: The time limit reaches the browser in the payload
The payload entry of a procedure capture SHALL end with the procedure's time
limit when one was declared: a whole number of milliseconds, `-1` for
`ui.NoLimit`, and nothing for the default, so a page rendered without a limit
is as it was. The policy SHALL be written in the entry then too (`overlap` for
the default policy), and the shards and resources it holds, if any, stay
between the policy and the limit. The limit's wire values SHALL be pinned for
server and browser by `browser/testdata/procedures.json`.

#### Scenario: Default limit
- **WHEN** a handler that calls a procedure declared without `ui.TimeLimit` is rendered
- **THEN** its entry has no limit member, `"uiPolicyTest.default"` for the default policy and `["uiPolicyTest.drop","drop"]` for `ui.Drop` (`ui` `TestTimeLimitInPayload`)

#### Scenario: Declared limit
- **WHEN** a handler that calls a procedure declared with `ui.TimeLimit(3*time.Minute)`, one with `Drop, ui.TimeLimit(ui.NoLimit)`, one with a limit and `ui.Refreshes`, and one with `Queue`, `ui.Refreshes` of a shard and a resource and the longest limit is rendered
- **THEN** the entries are `["uiTimeLimitTest.minute","overlap",180000]`, `["uiTimeLimitTest.none","drop",-1]`, `["uiTimeLimitTest.shards","overlap",["uiRefreshesTest.list"],1]` and `["uiTimeLimitTest.long","queue",[],["uiRefreshesTest.posts"],2147483647]` (`ui` `TestTimeLimitInPayload`)

#### Scenario: The table's values
- **WHEN** the whole numbers of the table's `timeLimits` are given to a declaration
- **THEN** it accepts exactly those the table marks valid, and `ui.NoLimit` travels as the table's `noLimit` (`ui` `TestSharedTimeLimits`)
