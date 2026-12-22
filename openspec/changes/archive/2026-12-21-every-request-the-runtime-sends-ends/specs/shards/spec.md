## ADDED Requirements

### Requirement: A shard declares its time limit
`ui.NewShard0` to `ui.NewShard3` SHALL take an optional `ui.TimeLimit(d)`
among their options, in any position beside `ui.Debounce`, `ui.Every` and
`ui.Live`. It SHALL set how long the browser waits for one request of the
shard, as "A shard request has a time limit" of `browser-runtime` says, in
whole milliseconds rounded down; `ui.TimeLimit(ui.NoLimit)` SHALL lift it. A
duration out of the range of procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`)
and a second `ui.TimeLimit` SHALL panic at start-up with a message naming the
shard, and the shard SHALL NOT be registered. The limit SHALL travel as the
marker word `limit=MS` after `every` and before `live`, `limit=0` for
`ui.NoLimit` and nothing for the default, so a page rendered without it is as
it was. A shard with `ui.Every` and `ui.TimeLimit` SHALL be polled as before.

#### Scenario: Words of a limited shard
- **WHEN** a shard is declared with `ui.Every(5*time.Second), ui.TimeLimit(300*time.Millisecond), ui.Debounce(time.Millisecond)`, another with `ui.TimeLimit(ui.NoLimit), ui.Live()` and one with `ui.Debounce(200ms), ui.Every(10s)`
- **THEN** their words are `debounce=1`, `every=5000`, `limit=300`; `limit=0`; and `debounce=200`, `every=10000`, and the first is polled (`ui` `TestShardTimeLimitWord`)

#### Scenario: Out of range or twice
- **WHEN** a shard is declared with `ui.TimeLimit(0)`, or with `ui.TimeLimit(time.Second), ui.Every(time.Second), ui.TimeLimit(time.Second)`, or with a nil option
- **THEN** the program panics while starting, naming the shard (`ui: shard "x": ui.TimeLimit(0s) is out of range`, `ui: shard "x" is declared with 2 ui.TimeLimit; give at most one`, `an option not made by ui.Debounce, ui.Every, ui.Live or ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

## MODIFIED Requirements

### Requirement: Shard options at registration
`ui.NewShard0` to `ui.NewShard3` SHALL take, after the component function,
any number of `ui.ShardOption` values, an interface made by `ui.Debounce`,
`ui.Every`, `ui.Live` and `ui.TimeLimit`; `ui.TimeLimit` is also an option of
procedures, forms and resources, the others of shards and resources only. A
shard without options SHALL behave and render exactly as before. An option
kind given twice SHALL make the constructor panic, naming the shard.

#### Scenario: Registration with an option
- **WHEN** a program declares `ui.NewShard1("hello.results", Results, ui.Debounce(300*time.Millisecond))`
- **THEN** it starts and `@results.Component(query)` renders the component in place

#### Scenario: Same option twice
- **WHEN** a shard is created with `ui.Every(time.Second), ui.Every(2*time.Second)`
- **THEN** the program panics while starting, naming the shard

#### Scenario: Live given twice
- **WHEN** a shard is created with `ui.Live(), ui.Live()`
- **THEN** the program panics while starting, naming the shard

### Requirement: Failure state of a shard
`Failed()` on a shard variable SHALL be the empty string on the server. In
the browser it SHALL hold, for the last request of that shard that ended in
failure, `status N` (N the HTTP status of a non-2xx answer), `network`,
`timeout` (no answer read whole within the request's time limit, capability
`browser-runtime`, requirement "A shard request has a time limit"),
`malformed response` (an answer that is not HTML), `update failed` (an answer
the browser could not put on the page) or `too large` (a request not sent:
over the server's limits). A success SHALL clear it; starting or superseding
a request SHALL NOT.

#### Scenario: Server error
- **WHEN** a render again answers 500 and the page shows `@Text(results.Failed())`
- **THEN** the text is `status 500` and the old content stays

#### Scenario: Update failed
- **WHEN** a render again answers with valid HTML but the shard's end comment was moved out of its parent
- **THEN** `results.Failed()` is `update failed`, not `malformed response`

#### Scenario: Cleared by a success
- **WHEN** the next render again succeeds
- **THEN** `results.Failed()` is empty

#### Scenario: Not sent
- **WHEN** a signal of the shard's scope grows past the server's limits and the browser does not send the request
- **THEN** `results.Failed()` is `too large` and `results.Pending()` is `false`

#### Scenario: No answer within the limit
- **WHEN** a deferred shard's request has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout`, `Pending()` is false and one `templstack:error` with `{ kind: "shard", name: "stats", status: 0, reason: "timeout" }` is dispatched (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`)
