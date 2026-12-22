## MODIFIED Requirements

### Requirement: Every request the runtime sends ends
A request the runtime sends on the page's behalf (a procedure call, a shard
request, a resource read, a form's submission in place and the hooks of its
direct uploads, a page refresh, and the load of a code module that a shard's
answer or the page's start-up waits for) SHALL end: with its answer; silently
when its page is released, a newer request of the same target supersedes it,
or the application cancels it; or after its time limit with the reason
`timeout`, through the path a `network` failure takes (`Failed()`,
`templstack:error`, the pending state ended), but for a hook of direct uploads,
which past its limit fails its file as a part that failed for good does, with
the field's error, `Failed()` empty and no event (capability `direct-uploads`,
"Hook requests have a time limit"). A `timeout` SHALL report status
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


### Requirement: A test's cap shortens the limit timers
When the page announces a cap ("The script element carries a test's time cap"
of `page-rendering`), the runtime SHALL make every limit timer of the requests
whose lapse the page sees as a `timeout` wait `min(limit, cap)`: procedure
calls, shard requests, resource reads, submissions in place (the upload stall,
re-armed by every progress, and the answer's wait once the body is sent),
direct-upload hooks and their parts' stall, and a shard answer's wait for its
code modules. A request that lapses SHALL fail as the uncapped one does: the
reason `timeout`, status 0, `templstack:error` with the kind, the name, status
0 and reason `timeout`, the request aborted; a direct-upload hook that lapses
fails its file as it does uncapped, with the field's error, `Failed()` empty
and no event ("Hook requests have a time limit" of `direct-uploads`). A
declared limit below the cap SHALL stay, `ui.NoLimit` SHALL stay unlimited and
set no timer, a hook waiting `min(its form's HookLimit, cap)`, and without the
option the default of 30 seconds and every declared limit SHALL hold. The
cap acts where a timer is armed and never on the wire: the limits the server
writes are not changed.

#### Scenario: A request without a declared limit fails at the cap
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a form submission without a declared limit are under way, each on a page of its own
- **THEN** each has one timer of 250 ms and none of 30 s, nothing happens at 249 ms, and at 250 ms its `templstack:error` event is `{ kind, name, status: 0, reason: "timeout" }` (`browser` `limit.cap.test.mjs`: `procedure: under a cap a request without a declared limit fails with timeout at 250 ms, not before`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A longer declared limit is capped
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 5000 ms
- **THEN** each fails with `timeout` at 250 ms, with one timer of 250 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 5000 is capped to the cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A shorter declared limit stays
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 100 ms
- **THEN** each fails with `timeout` at 100 ms, not before, with one timer of 100 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 100 under a cap still fails at 100 ms`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: No limit stays unlimited
- **WHEN** a cap of 250 ms is on and each of the four kinds declares `ui.NoLimit` and ten minutes pass
- **THEN** no limit timer was armed and no event was dispatched (`browser` `limit.cap.test.mjs`: `procedure: a declared no limit stays unlimited under a cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: Without the option the default holds
- **WHEN** no cap is announced and a request of each kind without a declared limit is under way
- **THEN** it has one timer of 30 s and fails with `timeout` at 30 s (`browser` `limit.cap.test.mjs`: `procedure: without the option the default 30 s holds`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: The largest cap
- **WHEN** the cap is 2^31-1 ms and a request has no declared limit
- **THEN** its timer is the default 30 s: a cap above every limit caps nothing (`browser` `limit.cap.test.mjs`: `the largest cap, 2^31-1, caps nothing a limit reaches`)

#### Scenario: A submission with files stalls at the cap
- **WHEN** a cap of 250 ms is on and a form that uploads files is submitted, with progress reported 150 ms in, and again with no progress at all
- **THEN** the stall timer is 250 ms, not 60 s, each progress arms 250 ms again, the submission fails with `timeout` 250 ms after the last progress (event kind `form`, the form's name) and its request is aborted (`browser` `limit.cap.test.mjs`: `files: a submission with no upload progress fails at the cap, and each progress restarts a capped timer`)

#### Scenario: The answer's wait after the body is sent is capped
- **WHEN** the same submission reports its body sent
- **THEN** the wait for the answer is one timer of 250 ms, not 30 s, and the submission fails with `timeout` at 250 ms (`browser` `limit.cap.test.mjs`: `files: the answer's wait once the body is sent is capped too`)

#### Scenario: A direct-upload hook that never answers
- **WHEN** a cap of 250 ms is on and the begin hook of a direct upload never answers
- **THEN** the hook has one timer of 250 ms and none of 30 s, the submission is pending at 249 ms, and at 250 ms the file fails: `Pending()` is false, the field `Cover` shows `could not be uploaded`, `Failed()` is empty and no `templstack:error` is dispatched (`browser` `limit.cap.test.mjs`: `a direct-upload hook that never answers fails its file at the cap`)

#### Scenario: A hook's declared limit under a cap
- **WHEN** a cap of 250 ms is on and the begin hook of a form whose marker ends with the hook limit `120000`, and in another run `100`, never answers
- **THEN** the hook has one timer of 250 ms for the first and of 100 ms for the second, the file fails at that moment and not before, with the field's error `could not be uploaded` and no event (`browser` `formDirect.limit.test.mjs`: `under a test's cap of 250 ms a hook limit of 120000 ms fails its file at 250 ms`, `under a test's cap of 250 ms a hook limit of 100 ms fails its file at 100 ms`)

#### Scenario: A shard answer's wait for a code module
- **WHEN** a cap of 250 ms is on and a shard's answer names a code module whose import takes 1000 ms
- **THEN** the wait has one timer of 250 ms and none of the default code limit, the event's reason is `timeout` with status 0 at 250 ms, and the shard keeps its old content (`browser` `limit.cap.test.mjs`: `a shard answer's wait for a module that takes 1000 ms fails with timeout at the cap, its message naming it`)

#### Scenario: A shard answer's wait without the cap
- **WHEN** no cap is announced and the same answer's module never loads
- **THEN** the wait has one timer of the code limit (30 s) and the event's reason is `timeout` with status 0 at it (`browser` `limit.cap.test.mjs`: `a shard answer's wait without the cap is the 30 s`)

#### Scenario: A call without a limit in a real browser
- **WHEN** a page is rendered while `uitest.CapTimeLimits(t, 300*time.Millisecond)` is on, and a click calls a procedure declared without a limit whose handler waits for its context
- **THEN** after about 300 ms, well before 3 s, `Failed()` reads `timeout`, the one event is `{ kind: "procedure", name: "e2eCap.hang", status: 0, reason: "timeout" }` and the server saw its context cancelled (`browser/e2e` `TestCappedTimeLimitInTheBrowser`)

#### Scenario: A direct upload's part that makes no progress
- **WHEN** a cap of 250 ms is on and a part of a direct upload makes no upload progress, and in another run reports progress every 200 ms for 2 s
- **THEN** the part has one stall timer of 250 ms and none of 60 s, its request is aborted at 250 ms and not before, and it is tried again after the waits of 1000, 2000 and 4000 ms as an uncapped one is; after the fourth try's stall at 8000 ms the field fails with the upload's problem text, every try is aborted and the uploads begun are aborted at the server; with progress every 200 ms it is not aborted and each progress arms 250 ms again (`browser` `limit.cap.rest.test.mjs`: `a part without progress is aborted at the cap, not at 60 s, and tried again as uncapped`, `a part with progress every 200 ms is not aborted; the cap counts from its last progress`, `without a cap a part keeps its 60 s`)

#### Scenario: Nothing is sent again after a capped timeout
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a submission in place without a declared limit time out, each on a page of its own, and 60 seconds pass
- **THEN** each page sent its one request, the one `templstack:error` event is the `timeout` of its kind, and no request of it is sent again at the timeout nor in the next 60 s (`browser` `limit.cap.rest.test.mjs`: `procedure: after its capped timeout no request is sent again for the next 60 s`, and the same titles for `shard`, `resource` and `form`)

