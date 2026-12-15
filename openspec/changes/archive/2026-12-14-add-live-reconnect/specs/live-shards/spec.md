## MODIFIED Requirements

### Requirement: Live shards at registration
`ui.Live()` SHALL be a shard option that makes the shard live. It SHALL take
a variadic list of `ui.LiveOption` values; this version defines one,
`ui.Reconnect`. The start comment of a live shard SHALL carry the word
`live=GEN`, GEN the shard's generation when the comment was written.
`ui.Reconnect(d)` SHALL panic when `d`, rounded to milliseconds, is outside
1 s to 30 s, and `ui.Live` SHALL panic when it is given twice, so both show
when the program starts.

#### Scenario: Live shard placed
- **WHEN** a program declares `ui.NewShard0("tool.cards", Cards, ui.Live())` and a page places it as instance 1 while its generation is 4294967300
- **THEN** its start comment reads `ts# TOKEN tool.cards 1 live=4294967300 []`

#### Scenario: Bound outside the range
- **WHEN** a program declares a live shard with `ui.Reconnect(500*time.Millisecond)` or `ui.Reconnect(time.Minute)`
- **THEN** the program panics when it starts, naming the range 1s to 30s

#### Scenario: Bound given twice
- **WHEN** a program declares `ui.Live(ui.Reconnect(2*time.Second), ui.Reconnect(5*time.Second))`
- **THEN** the program panics when it starts, saying the option is given twice

### Requirement: Frames of a live connection
The answer SHALL be one JSON array per line: `["open", [KEPT...]]` first,
with an optional third field, `["refresh", NAME, GEN]` per frame, `["ping"]`
every 15 s, `["reconnect"]` at the maximum age, `["shutdown"]` when the
server stops. The browser SHALL treat a malformed line, a line over 4 KiB,
or 45 s without a line as a lost connection.

#### Scenario: Idle connection
- **WHEN** a connection is open for 40 s without an invalidation
- **THEN** it has received the open frame and two `["ping"]` frames

#### Scenario: Unknown frame
- **WHEN** a line reads `["content","<p>x</p>"]`
- **THEN** the browser drops the connection as lost, and nothing is rendered from the line

### Requirement: A full server is retried slowly
A connection answered 429 or 503 SHALL end with the cause `capped` and SHALL
be tried again after the `Retry-After` seconds, bounded to 1 s and 10
minutes, or without that header after 60 s doubling up to 10 minutes.
Nothing that shortens a wait after a loss SHALL shorten this wait, and
`ui.Reconnect` SHALL NOT bound it.

#### Scenario: Proxy answers 503 during a deploy
- **WHEN** a connection is answered 503 without `Retry-After`, three times in a row
- **THEN** the attempts come after about 60, 120 and 240 s, and the page connects when the server accepts

#### Scenario: Back online while capped
- **WHEN** a connection was answered 503 with `Retry-After: 60` and the window fires `online` 5 s later
- **THEN** the next attempt still comes 60 s after the answer

### Requirement: Reconnecting after a lost connection
After an end with the cause `lost`, the browser SHALL connect again after
1 s, doubling up to its bound (30 s by default), each plus a random part of
up to a tenth. After `shutdown`, the first wait SHALL be uniform from 0 to
5 s, the later ones as after `lost`. The wait SHALL go back to 1 s only
after a connection stayed open 30 s; a connection that opens and is cut
sooner SHALL NOT reset it.

#### Scenario: Server down
- **WHEN** the server stays unreachable after a lost connection
- **THEN** the attempts come after about 1, 2, 4, 8, 16, 30, 30 s

#### Scenario: Cut after the open frame
- **WHEN** a proxy cuts each connection right after its open frame, ten times
- **THEN** the attempts come after about 1, 2, 4, 8, 16 s and then every 30 s

#### Scenario: A lasting connection resets the wait
- **WHEN** a connection stays open 30 s after earlier cuts and is then lost
- **THEN** the next attempt comes after about 1 s

#### Scenario: Restart
- **WHEN** a thousand pages receive `["shutdown"]` at once
- **THEN** their first attempts spread over 5 s

### Requirement: A server that does not come back
When the first attempt after a `lost` or `shutdown` end fails, the browser
SHALL render every live instance again once, so each shard's `Failed()` and
`templstack:error` show the failure. When a connection opens, every live
instance whose shard's `Failed()` is set SHALL render again once, also when
no frame names it.

#### Scenario: Tool stopped
- **WHEN** the server process ended and a visible page's first reconnection fails
- **THEN** each live shard sends one request, its `Failed()` reads `network`, and a `templstack:error` is dispatched

#### Scenario: Network back, nothing moved
- **WHEN** a page lost its connection to a server that kept running, its first attempt failed so each live shard's `Failed()` reads `network`, and a later connection opens with no refresh frame
- **THEN** each live shard sends one request and its `Failed()` reads empty after the answer

## ADDED Requirements

### Requirement: The bound in the open frame
When a kept shard was registered with `ui.Reconnect`, the open frame SHALL
be `["open", [KEPT...], MS]`, MS the smallest bound of the kept shards in
milliseconds; otherwise `["open", [KEPT...]]`. The browser SHALL treat an
MS outside 1000 to 30000 as a lost connection.

#### Scenario: Two bounds on a page
- **WHEN** a page lists `tool.cards` registered with `ui.Reconnect(5*time.Second)` and `tool.log` with `ui.Reconnect(10*time.Second)`, and both are kept
- **THEN** the open frame reads `["open",["tool.cards","tool.log"],5000]`

#### Scenario: No bound
- **WHEN** no kept shard was registered with `ui.Reconnect`
- **THEN** the open frame reads `["open", [KEPT...]]`, as before

### Requirement: Bound of the wait after a loss
The bound of the wait after a loss SHALL be the one the last open frame
named, or 30 s. No wait after a loss SHALL pass it: a wait whose random
part would pass it SHALL be the bound minus that random part instead.

#### Scenario: Bound of five seconds
- **WHEN** a page whose open frame named 5000 loses its connection and the server stays unreachable
- **THEN** the attempts come after about 1, 2, 4 s and then every 5 s, none later than 5 s after the one before

#### Scenario: Default bound
- **WHEN** a page whose open frame named no bound waits after a loss with the largest random part
- **THEN** no wait is longer than 30 s

### Requirement: Early attempts after a loss
While the wait after a `lost` end is pending, the browser SHALL connect at
once when the window fires `online`, when the page becomes visible
(`visibilitychange`, `pageshow`), or when a request of the runtime gets a
successful (2xx) answer of the server (a shard, procedure or stream
request, or a navigation fetch answered as a page of this build). The
spread after `shutdown` SHALL NOT be shortened.

#### Scenario: Back online
- **WHEN** a page waits 16 s after a loss and the window fires `online`
- **THEN** the page connects at once

### Requirement: An answer of the server hurries only after a network error
A successful answer of the server to another request SHALL start an early
attempt only when the last live attempt got no HTTP answer at all (a
network error). After an attempt answered with any status, or cut after it
opened, such an answer SHALL leave the wait as it is.

#### Scenario: A request answered during the wait
- **WHEN** a page waits after a live attempt that failed with a network error, and a procedure call of the page gets a 200 answer
- **THEN** the page connects at once

#### Scenario: Live endpoint failing while the server answers
- **WHEN** a proxy answers each live attempt with 502, or cuts it right after the open frame, while the page's polled shard gets 200 answers every second
- **THEN** the attempts come after about 1, 2, 4, 8 s, as without the answers

### Requirement: Early attempts are limited
The browser SHALL make at most one early attempt per second; evidence
within a second of the last one SHALL leave the pending wait as it is. A
failed early attempt SHALL continue the backoff where it was.

#### Scenario: Two online events
- **WHEN** the window fires `online` twice within a second during a wait after a loss, and the first attempt fails
- **THEN** one attempt is made at once and the second event changes nothing

#### Scenario: Early attempt fails
- **WHEN** an early attempt fails after waits of 1, 2 and 4 s
- **THEN** the next wait is about 8 s
