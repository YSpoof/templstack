## ADDED Requirements

### Requirement: Every request the runtime sends ends
A request the runtime sends on the page's behalf (a procedure call, a shard
request, a resource read, a form's submission in place and the hooks of its
direct uploads, a page refresh, and the load of a code module that a shard's
answer or the page's start-up waits for) SHALL end: with its answer; silently
when its page is released, a newer request of the same target supersedes it,
or the application cancels it; or after its time limit with the reason
`timeout`, through the path a `network` failure takes (`Failed()`,
`templstack:error`, the pending state ended). A `timeout` SHALL report status
0 whatever arrived before it, a body that never ended included: the answer
did not arrive whole. It SHALL NEVER be sent again by the runtime: its outcome
is unknown, as `network`'s is for a call or a submission, and the server may
have run it. No timer SHALL outlive its request, and a request that ends
within its limit SHALL leave no timer and no listener. Streams, the live
connection, the service worker's requests, the abort hook of direct uploads
and the development check after a navigation SHALL have no limit. A navigation
in place has its own (capability `client-navigation`). A page refresh past its
limit SHALL NOT send an event: it loads the page as a document, as a failed
fetch of it does ("A page refresh has a time limit").

#### Scenario: A body that never ends
- **WHEN** the headers of a shard's, a resource's or a form's answer arrive and its body never ends
- **THEN** the request is aborted at its limit and fails `timeout`, and the event's status is 0 although the headers came (`browser` `shard.limit.test.mjs`: `an answer whose body never ends times out`; `resource.limit.test.mjs`: `an answer whose body never ends times out`; `form.limit.test.mjs`: `an answer whose body never ends times out`)

#### Scenario: A network failure while the body is read
- **WHEN** the body of a form's 422 answer fails with a network error before the limit
- **THEN** the failure is `malformed response` with the headers' status 422, not a `timeout` (`browser` `form.limit.test.mjs`: `a network failure while the body is read reports the headers' status`)

#### Scenario: Never sent again
- **WHEN** a shard request, a resource read and a form submission have no answer until their limits pass, and 10 limits more pass
- **THEN** each request was sent once and each event was dispatched once (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`; `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`; `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

#### Scenario: No listener left
- **WHEN** 50 shard requests, 50 resource reads, 50 submissions, 50 submissions with direct uploads and 50 page refreshes are answered
- **THEN** the abort listeners on their signals are the number they were before (`browser` `shard.limit.test.mjs`: `no abort listener is left after 50 requests`; `resource.limit.test.mjs`: `no abort listener is left after 50 requests`; `form.limit.test.mjs`: `no abort listener is left on the page after 50 submissions`; `formDirect.limit.test.mjs`: `no abort listener is left after 50 submissions with direct uploads`; `navigateRefresh.limit.test.mjs`: `no abort listener is left after 50 refreshes`)

### Requirement: A shard request has a time limit
A shard's request (a signal change, `Refresh`, a deferred or lazy first load,
a poll) SHALL have a time limit in the browser: 30 seconds by default, or the
marker's `limit=MS`, `limit=0` meaning none and setting no timer. It SHALL be
counted in total from the request's first send until its body is read whole
and the code modules its answer names are loaded, so the resends of a network
failure ("Shard requests asked again after a network failure") count inside
it and are not given a limit of their own, and the author's hold
(`templstack:beforeshard`) and the swap take no part of it. A request refused
as too large SHALL arm no timer. An answer within the limit SHALL win and
clear the timer. Past the limit the runtime SHALL abort the request and fail
the shard with the reason `timeout` as for `network`: `Failed()` SHALL read
`timeout`, `templstack:error` SHALL be dispatched with kind `shard`, the
shard's name, status 0 and reason `timeout`, `Pending()` SHALL end, a deferred
shard's fallback SHALL stay, and the request SHALL NOT be sent again; the next
change, refresh or poll asks again. A polled shard SHALL keep polling, the
next poll after the backoff of a failure ("Polling pauses and backs off"). A
newer request of the same shard, and the release of the shard's page, SHALL
end the request silently, with its timer cleared.

#### Scenario: A deferred shard without an answer
- **WHEN** a deferred shard's request has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds, with one timer live; at 30 seconds the request is aborted, `Failed()` reads `timeout`, one `templstack:error` with `{ kind: "shard", name: "stats", status: 0, reason: "timeout" }` is dispatched, no timer is left, and no request is sent again however long it waits (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: An answer just before the limit
- **WHEN** the answer arrives 100 ms before the limit
- **THEN** the content is applied, no timer is left and nothing is told when the limit would have passed (`browser` `shard.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released before the limit
- **WHEN** the page of a waiting shard is released, and the limit's moment passes later
- **THEN** the request is aborted and its timer cleared at the release, and no event or console line results (`browser` `shard.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`)

#### Scenario: A newer request
- **WHEN** a request is replaced by a newer one of the same shard 10 seconds into its wait
- **THEN** the older is aborted and its timer cleared at once, nothing is told at its limit, and the newer has a full limit of its own and fails `timeout` 30 seconds after its send (`browser` `shard.limit.test.mjs`: `a request replaced by a newer one is silent; the newer has its own limit`)

#### Scenario: A limit of the marker's own
- **WHEN** a marker carries `limit=300` and another `limit=0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer, never fails and is never aborted, whatever time passes, and `limit=0` is never a 0 ms timer (`browser` `shard.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`)

#### Scenario: A polled shard
- **WHEN** a shard with `every=5000` and `limit=1000` has a poll without an answer
- **THEN** the poll fails `timeout` after 1000 ms, the next poll goes out twice the interval later and fails the same, and the poll after that goes out four intervals later (`browser` `shard.limit.test.mjs`: `a polled shard whose poll hangs times out and polls again after the backoff`)

#### Scenario: Resends inside one limit
- **WHEN** a request with `limit=1000` fails without an answer at once, is sent again after 100 ms, fails again, and is sent a third time after 200 ms more
- **THEN** it fails `timeout` 1000 ms after its first send, with three requests sent in all (`browser` `shard.limit.test.mjs`: `resends of a request without an answer count inside its one limit`)

#### Scenario: Too large to send
- **WHEN** a signal of the shard's scope grows past the server's limits
- **THEN** no request is sent, `Failed()` reads `too large` and no timer was armed and no listener added (`browser` `shard.limit.test.mjs`: `a request over the server's limits, not sent, leaves no timer and no listener`)

### Requirement: A shard's ride has its carrier's time limit
A shard request sent inside a procedure call or a submission (a ride: the call
or the submission declares the shard, "Stale shards named by a procedure")
SHALL have no timer of its own: its carrier's limit applies, and none under
`ui.NoLimit`. The code modules that its answer names SHALL still be bounded
("A code module wait has a time limit").

#### Scenario: A ride under a call without a limit
- **WHEN** a call of a procedure declared with `ui.TimeLimit(ui.NoLimit)` that refreshes a shard is made, and its answer's shard names a code module that never loads
- **THEN** one request is sent and no timer is set, however long it waits; once the answer arrives the module's wait has its limit, and at 30 seconds one `templstack:error` of kind `shard` and reason `timeout` is dispatched and no timer is left (`browser` `shard.rideLimit.test.mjs`: `a ride under a call without a limit sets no timer; the code module its answer names is still bounded`)

### Requirement: A code module wait has a time limit
A wait of the runtime for the import of a code module that a shard's answer
names, or that the page names at start-up, SHALL end after 30 seconds
(`codeLimit`) for that waiter only, failing it with the short `timeout`: the
import SHALL go on, stay cached and serve later waiters, and a later wait SHALL
wait again up to its own limit. A shard answer's lapse SHALL fail the shard
`timeout`, with the answer's status 0 and its fallback or old content staying;
the start-up's lapse SHALL fail as a module that failed to load does. A
rejected import SHALL stay failed for the document, and a settled one SHALL
leave no timer. The code load of a navigation in place, and of the page code
it parses, SHALL set no timer of its own: the navigation's own limit bounds it,
and a navigation that waits for a module a lapsed waiter gave up on SHALL stay
pending and work when the import settles.

#### Scenario: A limited wait
- **WHEN** a shard answer's wait for a module has no import for 30 seconds, and a later answer names it again
- **THEN** the first fails with `timeout` at 30 seconds exactly and not before, the second waits again with a timer of its own, the module is imported once, and when it settles the second wait is served and no timer is left (`browser` `code.limit.test.mjs`: `a limited wait fails at its limit for itself only; a later one waits again, and the import serves it once it settles`)

#### Scenario: A navigation waiting on the same module
- **WHEN** a navigation's load and a shard answer's wait name the same module that never settles, and 30 seconds pass
- **THEN** only the answer's wait fails (`timeout`), the navigation's load set no timer, stays pending, and works once the import settles (`browser` `code.limit.test.mjs`: `a limited lapse leaves a navigation's load of the same module pending and usable`)

#### Scenario: Navigation loads set no timer
- **WHEN** `loadPageCode` and a load marked as a navigation's wait for a module that never loads
- **THEN** no timer is set (`browser` `code.limit.test.mjs`: `a navigation's loads set no timer: loadPageCode and loadCode with false`)

#### Scenario: A view's module loads late
- **WHEN** a view navigation's code module loads after 30 seconds
- **THEN** the view is not failed by a code limit and its route is rendered by the browser (`browser` `navigate.viewLoad.test.mjs`: `a view's code module that loads past 30 s does not fail the view: navigation's own bound only, no code limit`)

#### Scenario: Settled and rejected imports
- **WHEN** an import resolves, and another rejects and is asked for again
- **THEN** neither leaves a timer, and the rejected one stays rejected for the document (`browser` `code.limit.test.mjs`: `an import that settles leaves no timer; a rejected one stays rejected`)

#### Scenario: A shard whose answer names a hung module
- **WHEN** a shard's answer, with `limit=0` and the status 200, names a module that never loads
- **THEN** at 30 seconds one `templstack:error` with reason `timeout` and status 0 is dispatched, and the fallback stays (`browser` `code.limit.test.mjs`: `a shard whose answer names a hung module fails with timeout at 30 s, also without a limit of its own`)

#### Scenario: The limit
- **WHEN** `codeLimit` is read
- **THEN** it is 30000 (`browser` `code.limit.test.mjs`: `the limit of an import is 30 s`)

### Requirement: A resource request has a time limit
The request of a resource's read or refresh (one set or a batch) SHALL have a
time limit in the browser: 30 seconds by default, or the entry's `limit=MS`,
`limit=0` meaning none and setting no timer. It SHALL be counted per request
from its send until its answer is read whole, the resends of a network
failure ("Resource reads asked again after a network failure") counted inside
it. An answer within the limit SHALL win and clear the timer. Past the limit
the runtime SHALL abort the request and fail every set of the request that
is still the latest of its entry with the reason `timeout` as for `network`:
each set's `Failed()` SHALL read `timeout` and keep the values shown, one
`templstack:error` of kind `resource`, status 0 and reason `timeout` SHALL be
dispatched, a handler awaiting the read SHALL reject with the short `timeout`,
and the request SHALL NOT be sent again. A request that a newer one
superseded SHALL report nothing at its limit (it is aborted then), and the
release of the page SHALL end the request silently and clear its timer.

#### Scenario: A request without an answer
- **WHEN** a resource's read has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds with one timer live; at 30 seconds the request is aborted, the value shown stays, `Failed()` reads `timeout`, one event `{ kind: "resource", name: "posts", status: 0, reason: "timeout" }` is dispatched, no timer is left and the request is never sent again (`browser` `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: An answer just before the limit
- **WHEN** the answer arrives 100 ms before the limit
- **THEN** the value shows, no timer is left and nothing fails when the limit passes (`browser` `resource.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released before the limit
- **WHEN** the page is released during the wait
- **THEN** the request is aborted, the timer cleared, and nothing is reported when the limit passes (`browser` `resource.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`, `no timer outlives its page, also when the fetch ignores the abort`)

#### Scenario: Superseded
- **WHEN** a request is superseded by a newer one that is answered, and the older one's limit passes
- **THEN** the older is aborted at its limit and nothing is reported or shown (`browser` `resource.limit.test.mjs`: `a request superseded when its limit passes reports nothing`)

#### Scenario: A limit of the entry's own
- **WHEN** an entry carries `limit=300` and another `limit=0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer and is never aborted, whatever time passes (`browser` `resource.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`)

#### Scenario: A handler awaiting the read
- **WHEN** a handler awaits a resource's read that has no answer
- **THEN** at the limit the handler stops with the console line `templstack: handler c.4 failed`, the error's short `timeout`, and the statements after the read did not run (`browser` `resource.limit.test.mjs`: `a handler awaiting the read rejects with timeout, as with a network failure`)

#### Scenario: Resends inside one limit
- **WHEN** a request with `limit=1000` fails without an answer and is sent again after 100 ms
- **THEN** it fails `timeout` 1000 ms after its first send, with two requests sent (`browser` `resource.limit.test.mjs`: `resends of a request without an answer count inside its one limit`)

### Requirement: A form submission in place has a time limit
A form's submission in place SHALL have a time limit in the browser. A
submission without files SHALL have 30 seconds, or the form's declared limit
(the eighth member of its marker, `-1` meaning none and setting no timer), in
total from its send until its answer is read whole. A submission with files,
whose body reports its progress, SHALL have 60 seconds without upload progress
while the body is sent, each progress event starting them again, and then the
answer's limit, 30 seconds or the declared one, from the moment the body is
fully sent; a body that never reports its end SHALL be bounded by the 60
seconds, also under a shorter declared limit, and a declared `-1` SHALL lift
the answer's wait only. An answer within the limit SHALL win and clear the
timer. Past a limit the runtime SHALL abort the request and fail the
submission with the reason `timeout` as for `network`: `Failed()` SHALL read
`timeout`, the errors shown SHALL stay, `templstack:error` SHALL be dispatched
with kind `form`, the form's name, status 0 and reason `timeout`, `Pending()`
SHALL end and the visitor SHALL be able to submit again. The submission SHALL
NOT be sent again by the runtime: its outcome is unknown and the server may
have run it. `f.Cancel()` and the release of the page SHALL end it silently,
with the timer cleared, and a request through `XMLHttpRequest` SHALL be
aborted.

#### Scenario: A submission without an answer
- **WHEN** a form's submission has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds with one timer live; at 30 seconds the request is aborted, `Pending()` is false, `Failed()` reads `timeout`, one `templstack:error` with `{ kind: "form", name: "add", status: 0, reason: "timeout" }` is dispatched, no timer is left, nothing is sent again, and a second submit is sent (`browser` `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

#### Scenario: An answer just before the limit
- **WHEN** a 422 answer arrives 100 ms before the limit
- **THEN** the errors show, no timer is left and nothing fails when the limit passes (`browser` `form.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released or cancelled
- **WHEN** the page of a submission is released, and another's submission is cancelled with `f.Cancel()`
- **THEN** both timers are cleared, nothing is reported when the limit passes, and the cancelled form reads `Pending()` false and `Failed()` empty (`browser` `form.limit.test.mjs`: `a release or a cancel during the wait is silent, also after the limit's moment`)

#### Scenario: A marker's limit
- **WHEN** a form's marker ends with `300`, and another's with `-1`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer and stays pending whatever time passes (`browser` `form.limit.test.mjs`: `a marker's limit of 300 ms fails then; -1 sets no timer`)

#### Scenario: Upload progress
- **WHEN** a submission with files reports progress every 50 seconds for 200 seconds, and then none for 60 seconds
- **THEN** it is still pending after the 200 seconds, nothing fails at 59.999 seconds without progress, and at 60 seconds it fails `timeout` and its request is aborted (`browser` `form.limit.test.mjs`: `files: upload progress keeps a submission going past 60 s; 60 s without progress ends it`)

#### Scenario: The body sent, no answer
- **WHEN** a submission with files has its body reported sent after 50 seconds and gets no answer
- **THEN** nothing fails until 30 seconds later, then it fails `timeout`; with the marker's `-1` it never fails (`browser` `form.limit.test.mjs`: `files: once the body is sent the answer has 30 s, the marker's limit`)

#### Scenario: A body that never reports
- **WHEN** a submission with files and the marker's limit `300` reports neither progress nor its end
- **THEN** it is pending at 59.999 seconds and fails `timeout` at 60 seconds (`browser` `form.limit.test.mjs`: `files: a body that never reports progress or its end is bounded by 60 s, also under a shorter answer limit`)

#### Scenario: Through XMLHttpRequest
- **WHEN** a submission with files sent by `XMLHttpRequest` has no progress for 60 seconds, and 600 more seconds pass
- **THEN** it fails `timeout`, the request is aborted once and only one POST was sent (`browser` `form.limit.test.mjs`: `files: a submission through XMLHttpRequest that times out is aborted and never sent again`)

## MODIFIED Requirements

### Requirement: Event on a failed request

The runtime SHALL dispatch `templstack:error` on the page's `document` when a request of a procedure, stream, shard, resource or form failed, after its `Failed()` was set and its pending state and policy turn ended. The detail SHALL be `{ kind, name, status, reason }`: kind `procedure`, `stream`, `shard`, `resource` or `form`; status the HTTP status once headers arrived, else 0, and 0 for a `timeout` whatever arrived before it; reason the text `Failed()` shows. It SHALL NOT bubble nor be cancelable.

#### Scenario: Procedure answered 500

- **WHEN** a call of procedure `posts.remove` is answered with status 500
- **THEN** one `templstack:error` with detail `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` reaches a listener on `document`

#### Scenario: Retry from the listener

- **WHEN** a listener of `templstack:error` for a `drop` procedure calls it again
- **THEN** `Pending()` is false inside the listener and the new call is sent

#### Scenario: No answer

- **WHEN** a shard request fails without an answer, or a form submission is refused in the browser as too large
- **THEN** the event's status is 0 and its reason is `network` or `too large`

#### Scenario: A timeout after the headers

- **WHEN** a shard's, a resource's or a form's answer has its headers but its body does not end within the limit
- **THEN** the event's status is 0 and its reason is `timeout` (`browser` `shard.limit.test.mjs`: `an answer whose body never ends times out`; `resource.limit.test.mjs`: `an answer whose body never ends times out`; `form.limit.test.mjs`: `an answer whose body never ends times out`)

### Requirement: Option words of a shard marker
The start comment of a shard with options SHALL carry them as words after
the placement word: `debounce=MS`, `every=MS`, `limit=MS` and `live=GEN`, in
that order, MS the delay or the time limit in whole milliseconds (`limit=0`
meaning no limit), GEN a whole number below 2^53; a lazy placement SHALL carry
`lazy`. A number outside the limits of the shared table (`limit` from 0 to
2^31-1), a word that takes a number without one, or a word given twice SHALL
make the marker malformed: no shard is bound and no request is sent.

#### Scenario: Marker of a debounced shard
- **WHEN** a shard registered with `ui.Debounce(300*time.Millisecond)` is placed with `Component` as instance 1
- **THEN** its start comment reads `ts# TOKEN hello.results 1 debounce=300 PAYLOAD`

#### Scenario: Out of range
- **WHEN** a start comment with the page's token carries `every=10`
- **THEN** the console reports the shard as skipped and no timer is started

#### Scenario: Marker of a live polled shard
- **WHEN** a shard registered with `ui.Every(5*time.Second), ui.Live()` is placed lazily as instance 2
- **THEN** its start comment reads `ts# TOKEN tool.cards 2 lazy every=5000 live=GEN PAYLOAD`, GEN the shard's generation

#### Scenario: Live without a generation
- **WHEN** a start comment with the page's token carries `live`
- **THEN** the console reports the shard as skipped and its name is not listed on a live connection

#### Scenario: The browser reads the limit word
- **WHEN** a start comment reads `every=5000 limit=300 live=2` or `defer limit=0`, and others read `limit`, `limit=-1`, `limit=2147483648`, `live=1 limit=3` or `limit=3 debounce=5`
- **THEN** the first two give the limits 300 and 0 and the others are malformed; a shard without the word has the default limit 30000 and `limit=0` means none (`browser` `limit.wire.test.mjs`: `a shard's limit word reads in its place and range`, `a limit word's milliseconds: the default without it, none for 0`)

#### Scenario: Limited shards
- **WHEN** shards are declared with `ui.Every(5*time.Second), ui.TimeLimit(300*time.Millisecond), ui.Live()`, with `ui.TimeLimit(ui.NoLimit)` and placed with `Defer`, and with `ui.TimeLimit(2147483647*time.Millisecond)`
- **THEN** the start comments read `ts# TOKEN tool.slow 5 every=5000 limit=300 live=1 []`, `ts# TOKEN tool.patient 6 defer limit=0 []` and `ts# TOKEN tool.longest 7 limit=2147483647 []`, they read back in document order, and the table's malformed forms (`limit`, `limit=-1`, `limit=2147483648`, `limit=300 limit=300`, `limit=300 every=1000`, `live=1 limit=300`) are skipped (`internal/render` `TestShardStartsSharedTable`; the table `browser/testdata/shards.json`)
