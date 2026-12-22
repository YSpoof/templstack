## MODIFIED Requirements

### Requirement: Options of a resource
A resource SHALL accept `ui.Debounce`, `ui.Live` (capability `live-resources`)
and `ui.TimeLimit`. `ui.TimeLimit(d)` SHALL set how long the browser waits
for one request of the resource, as "A resource request has a time limit" of
`browser-runtime` says, in whole milliseconds rounded down;
`ui.TimeLimit(ui.NoLimit)` lifts it. A duration out of the range of
procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`), `ui.Every`, an option made
otherwise, and a second option of one kind SHALL panic at declaration, naming
the resource.

#### Scenario: A shard option
- **WHEN** a resource is declared with `ui.Every(time.Second)`
- **THEN** the declaration panics naming the resource

#### Scenario: A limit out of range or twice
- **WHEN** a resource is declared with a `ui.TimeLimit` one millisecond above 2^31-1 ms, or with `ui.TimeLimit(time.Second), ui.TimeLimit(ui.NoLimit)`
- **THEN** the declaration panics naming the resource (`ui: resource "x": ui.TimeLimit(` ... `) is out of range`, `ui: resource "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

### Requirement: A captured resource in a payload
A resource captured in a payload SHALL be written as its name, or as
`[NAME, WORDS…]` for one declared with options, the words in the order
`debounce=MS` (`ui.Debounce`), `limit=MS` (`ui.TimeLimit`, `limit=0` for
`ui.NoLimit`, nothing for the default) and `live` (`ui.Live`); a capture
SHALL decide nothing about what the table carries. An embedded result SHALL
equal the endpoint's item for the same visitor and arguments. The runtime
SHALL refuse an entry whose `limit` is negative, above 2^31-1, written with a
leading zero or twice, or out of its place.

#### Scenario: Debounced
- **WHEN** a marker captures a resource `shop.quote` declared with `ui.Debounce(300*time.Millisecond)`
- **THEN** its entry is `["shop.quote","debounce=300"]`

#### Scenario: Limited
- **WHEN** a payload captures a resource declared with `ui.Live(), ui.TimeLimit(1500*time.Microsecond), ui.Debounce(300*time.Millisecond)` and one with `ui.TimeLimit(ui.NoLimit)`
- **THEN** the entries are `["uiLimitKindsTest.resource","debounce=300","limit=1","live"]` and `["uiLimitKindsTest.resourceNone","limit=0"]` (`ui` `TestResourceTimeLimitWord`)

#### Scenario: The browser reads the word
- **WHEN** the runtime reads the entries `["r.x","limit=300"]`, `["r.x","debounce=5","limit=0","live"]` and `["r.x","limit=2147483647","live"]`, and then `["r.x","limit=-1"]`, `["r.x","limit=2147483648"]`, `["r.x","live","limit=3"]`, `["r.x","limit=3","debounce=5"]`, `["r.x","limit=3","limit=3"]` and `["r.x","limit=01"]`
- **THEN** the first three give the resource's name and each of the others is refused (`browser` `limit.wire.test.mjs`: `a resource's entry takes the limit word between debounce and live`)

### Requirement: Failed resource requests
A set answered `[STATUS]`, a request answered with another status than
200 or 204, a network failure, a request without an answer read whole within
its time limit or a malformed answer SHALL keep the values shown, set
`Failed()` to `status N`, `stale page`, `network`, `timeout` (capability
`browser-runtime`, requirement "A resource request has a time limit") or
`malformed response`, and dispatch `templstack:error` with kind
`resource`. A success SHALL clear `Failed()`. A redirect answer SHALL be
followed as a shard's, unless none of its sets is current.

#### Scenario: One set fails
- **WHEN** an answer holds `[404]` for one set and a value for another
- **THEN** the other set shows its value and `Failed()` is `status 404`

#### Scenario: No answer within the limit
- **WHEN** a resource request has no answer for 30 seconds
- **THEN** each set of it fails with `timeout`, keeping the value shown, and one `templstack:error` with `{ kind: "resource", status: 0, reason: "timeout" }` is dispatched (`browser` `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`)
