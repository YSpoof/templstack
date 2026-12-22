## MODIFIED Requirements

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
SHALL enforce no limit of its own. The same `ui.TimeLimit` SHALL be an option
of the other declarations whose requests the runtime sends: `ui.NewForm`, the
resource constructors (`ui.NewResource0` to `ui.NewResource3`) and
`ui.NewShard0` to `ui.NewShard3`, under the rules above with the kind named in
the panic (`ui: form "x": ...`); `ui.Debounce`, `ui.Every` and `ui.Live` SHALL
stay options of shards and resources only, so that they do not compile on a
procedure or a form. A stream SHALL NOT take it:
its limits are `ui.StreamLimits`.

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

#### Scenario: One option for every kind
- **WHEN** `ui.TimeLimit(time.Second)` is held as an option of a procedure, a form, a resource and a shard, and `ui.Debounce`, `ui.Every` and `ui.Live` are tested as options of a procedure and of a form
- **THEN** the first is an option of all four, and the others are none of a procedure's or a form's (`ui` `TestShardOptionsNotOfProceduresOrForms`)

#### Scenario: Exported names
- **WHEN** the exported names of `ui` are listed
- **THEN** `TimeLimit` and `NoLimit` are among them (`ui` `TestExportedNames`)
