# Spec Delta

## MODIFIED Requirements

### Requirement: Shard options at registration
`ui.NewShard0` to `ui.NewShard3` SHALL take, after the component function,
any number of `ui.ShardOption` values, made only by `ui.Debounce`,
`ui.Every` and `ui.Live`. A shard without options SHALL behave and render
exactly as before. An option kind given twice SHALL make the constructor
panic, naming the shard.

#### Scenario: Registration with an option
- **WHEN** a program declares `ui.NewShard1("hello.results", Results, ui.Debounce(300*time.Millisecond))`
- **THEN** it starts and `@results.Component(query)` renders the component in place

#### Scenario: Same option twice
- **WHEN** a shard is created with `ui.Every(time.Second), ui.Every(2*time.Second)`
- **THEN** the program panics while starting, naming the shard

#### Scenario: Live given twice
- **WHEN** a shard is created with `ui.Live(), ui.Live()`
- **THEN** the program panics while starting, naming the shard

### Requirement: Polling
For a shard registered with `ui.Every(d)`, each instance on the page SHALL
render again its current interval after its last request ended, the first
time `d` later by a random part of up to a tenth of `d`. A request SHALL
never be sent by the timer while one of the instance is queued or under way.
The timer SHALL stop when the instance's part of the page is released. A
poll SHALL NOT empty navigation's cache of fetched pages.

#### Scenario: Live counter
- **WHEN** a page places a shard registered with `ui.Every(5*time.Second)` and stays visible for 16 s without other requests
- **THEN** three requests are sent, at about 5, 10 and 15 s, each up to 0.5 s later

#### Scenario: Released
- **WHEN** the shard's parent renders again without it, or the visitor navigates away
- **THEN** no further poll is sent

#### Scenario: Fast while a job runs
- **WHEN** a shard registered with `ui.Every(10*time.Second)` answers its first poll with `X-Templstack-Poll: 1000`
- **THEN** the next poll comes about 1 s after that answer

### Requirement: Polling pauses and backs off
While the document is hidden no poll SHALL be sent; a poll that came due
SHALL be sent when the document becomes visible. After a failed request the
wait SHALL double, up to 8 times the current interval, and return to the
interval after a success. After an answer with a 4xx status other than 408
and 429, polling SHALL stop until the next argument change or `Refresh()`. A
current interval of zero SHALL stay zero after a failure.

#### Scenario: Hidden tab
- **WHEN** the document is hidden for a minute and then shown
- **THEN** no request is sent while it is hidden and one is sent when it is shown

#### Scenario: Failures
- **WHEN** polls of a 5 s shard keep failing
- **THEN** the waits are 10, 20, 40, 40 s, and after one success 5 s again

#### Scenario: Signed out
- **WHEN** a poll is answered with 401 after the visitor signed out in another tab
- **THEN** no further poll is sent until the shard's arguments change or it is refreshed

#### Scenario: Stopped shard fails a refresh
- **WHEN** a shard whose last answer named `X-Templstack-Poll: 0` is refreshed and the request fails
- **THEN** no poll is scheduled

## ADDED Requirements

### Requirement: Poll interval chosen by the render
`ui.PollIn(d)` SHALL be a component that renders nothing and asks for the
next poll of the shard rendering it in `d`. A shard answer of a render that
asked SHALL carry `X-Templstack-Poll` with the wait in whole milliseconds:
0 for zero, 1000 for less than 1 s, 86400000 for more than 24 h. Several
asks SHALL give the shortest positive wait, or 0 when all asked for zero.

#### Scenario: Running job
- **WHEN** a polled shard renders `@ui.PollIn(time.Second)` because a job runs
- **THEN** its answer carries `X-Templstack-Poll: 1000`

#### Scenario: Two asks
- **WHEN** one render asks for `ui.PollIn(0)` and `ui.PollIn(5*time.Second)`
- **THEN** the answer carries `X-Templstack-Poll: 5000`

#### Scenario: Below the minimum
- **WHEN** a render asks for `ui.PollIn(200*time.Millisecond)`
- **THEN** the answer carries `X-Templstack-Poll: 1000`

### Requirement: Where a poll request counts
`ui.PollIn` SHALL count only in the scope of the shard whose request is
answered, not inside a shard nested in it, and SHALL do nothing in a page's
first render. It SHALL fail the render, as a failing component does, when
rendered outside every shard, in a shard registered without `ui.Every`, or
with a negative `d`.

#### Scenario: Page's first render
- **WHEN** a page places a polled shard that renders `@ui.PollIn(time.Second)`
- **THEN** the page renders and its first poll waits the interval of `ui.Every`

#### Scenario: Shard without Every
- **WHEN** a shard registered without `ui.Every` renders `@ui.PollIn(time.Second)`
- **THEN** the render fails with an error naming the shard and `ui.Every`

#### Scenario: Nested shard asks
- **WHEN** a polled shard's render again places a nested polled shard that renders `@ui.PollIn(time.Second)`
- **THEN** the outer answer carries no `X-Templstack-Poll` for that ask

### Requirement: Poll header in the browser
The current interval of a polled instance SHALL be the one the last
successful answer named, or `d` when it named none. The browser SHALL take `X-Templstack-Poll` from a successful answer (200, or
204 unchanged) of a polled shard when it is 0 or a whole number from 1000 to
86400000, and SHALL otherwise ignore it, reported once per instance in
development mode. Zero SHALL send no poll until the next argument change,
`Refresh()` or frame of a live shard.

#### Scenario: Stopped until refreshed
- **WHEN** an answer carries `X-Templstack-Poll: 0`
- **THEN** no poll is sent, and after a `Refresh()` the interval is that of the refresh's answer

#### Scenario: Answer without the header
- **WHEN** an answer of a shard registered with `ui.Every(10*time.Second)` carries no `X-Templstack-Poll` after one that carried `1000`
- **THEN** the next poll comes about 10 s after it

#### Scenario: Malformed value
- **WHEN** an answer carries `X-Templstack-Poll: 1e3`
- **THEN** the next poll waits the interval of `ui.Every`

### Requirement: Digest of a shard answer
A successful render again SHALL also carry `X-Templstack-Digest`: the first
16 bytes of the SHA-256 of the content as sent, with that render's token
removed when it has one and each ` nonce="N"` of the render's own nonce N
written as ` nonce=""`, as 22 characters of unpadded base64url, so two
renders of the same content have one digest.

#### Scenario: Same rows, new token
- **WHEN** a shard renders the same rows twice, each render with its own token
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Script with a per-request nonce
- **WHEN** a shard renders the same `<script nonce="N">` content twice under a middleware that sets a new nonce per request
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Render without a token
- **WHEN** a shard's render carries no token
- **THEN** the digest is of the content as sent

### Requirement: Unchanged answer
A shard request whose `X-Templstack-Digest` equals the digest of its new
render SHALL be answered 204 with that `X-Templstack-Digest`,
`Cache-Control: no-store`, `X-Templstack-Poll` when the render asked, no
body and no token. The checks, middleware and render SHALL run as for any
request; a digest of another form SHALL be ignored.

#### Scenario: Poll of an idle list
- **WHEN** a poll carries the digest of the content it shows and the rows did not change
- **THEN** the answer is 204 with the same `X-Templstack-Digest` and no body

#### Scenario: Changed rows
- **WHEN** a poll carries the digest of the old rows and a row was added
- **THEN** the answer is 200 with the new content and its digest

#### Scenario: Redirect wins
- **WHEN** a request carries a digest and the render redirects
- **THEN** the answer is the shard redirect answer

### Requirement: The browser sends a digest
The browser SHALL send `X-Templstack-Digest` only with the digest of the
last answer it applied to that instance, and only when the request's
arguments and signal values equal those the instance held right after that
answer was applied with nothing kept.

#### Scenario: Visitor typed since
- **WHEN** the visitor changed a signal of the shard's scope after the last answer was applied
- **THEN** the next request carries no digest

#### Scenario: First load
- **WHEN** a deferred shard loads
- **THEN** the request carries no digest

### Requirement: Unchanged answer in the browser
On a 204 answer whose `X-Templstack-Digest` equals the digest it sent, the
browser SHALL leave the content and its bindings as they are, start no view
transition, dispatch no `templstack:shard`, and end the request as a
success. Any other 204 without a redirect header SHALL be a malformed
response.

#### Scenario: Unchanged poll
- **WHEN** a poll is answered 204 with the digest it sent
- **THEN** no node of the shard changes, `Pending()` turns false, `Failed()` is empty and no `templstack:shard` is dispatched

#### Scenario: Forged 204
- **WHEN** a shard request without a digest is answered 204 with `X-Templstack-Digest`
- **THEN** the content stays and `Failed()` reads `malformed response`

### Requirement: Script changes survive an unchanged answer
Text and attributes that a script changed inside a shard SHALL stay after an
unchanged answer, since nothing is morphed; a changed answer SHALL reset
them as before.

#### Scenario: Script set a class
- **WHEN** a script added `class="open"` to an element of a polled shard and the next poll is answered as unchanged
- **THEN** the element keeps `class="open"`
