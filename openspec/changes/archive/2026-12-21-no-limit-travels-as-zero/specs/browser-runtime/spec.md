## MODIFIED Requirements

### Requirement: Procedure entries are checked
The runtime SHALL accept as a procedure's payload entry only a non-empty name,
or a pair of a non-empty name and `drop`, `latest` or `queue`, or `null`, the
zero procedure (A zero handle reads at rest), and these forms MAY end with
the time limit: a whole number of milliseconds from 1 to 2^31-1, or `0` for no
limit (`ui.NoLimit`; no payload carries a negative number); the
policy is written before it then (`overlap` for the default one). It SHALL
skip, with a console error, a binding whose entry has another form (a limit
below 0, above 2^31-1 or not a whole number, a limit not in last place or
twice, a limit in an entry of a restarting trigger), and one whose entry gives
a procedure another policy or another time limit than an earlier entry of the
same page, the console naming the limits.

#### Scenario: Unknown policy
- **WHEN** a payload holds `["shop.pay","overlap"]` for a procedure
- **THEN** the binding is skipped and the console names it

#### Scenario: Two policies on one page
- **WHEN** one binding gives `shop.pay` the policy `drop` and another on the same page `queue`
- **THEN** the second binding is skipped and the console names it

#### Scenario: Malformed limits
- **WHEN** a payload holds `["p","drop",-1]` or `["p","overlap",-2]` for a procedure, or an entry whose limit is `1.5` or `2147483648`
- **THEN** the binding is skipped, no request is sent and the console names it (`browser` `runtime.policy.test.mjs`: `a procedure entry of another form skips its binding`; `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`, which refuses `-1`, `-2`, `1.5` and `2^31`)

#### Scenario: A limit of 0 is no limit
- **WHEN** a payload holds `["app.save","drop",0]`, `["c","queue",[],["s"],0]` and `["d","overlap",["sh"],0]` for procedures
- **THEN** each entry is read, with no limit, and the entries without a limit member read the default 30000 (`browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`; `procedure.limit.test.mjs`: `call limits follow the shared table`)

#### Scenario: Two time limits on one page
- **WHEN** one binding gives `app.save` the entry `["app.save","overlap",100]` and another on the same page `"app.save"`
- **THEN** the second binding is skipped and the console says `time limit 100 on this page, not 30000` (`browser` `procedure.limit.test.mjs`: `an entry that gives a procedure a second time limit skips its binding`)

#### Scenario: The table's entries
- **WHEN** the entries of the table's `timeLimits` are read, with the limit left out or not
- **THEN** a valid entry reads its limit (the default 30000 when none) and an invalid one is refused with `procedure expected` (`browser` `procedure.limit.test.mjs`: `call limits follow the shared table`; `singleflight.declare.test.mjs`, `stream.restart.test.mjs`: the entry's `limit` member; `runtime.events.test.mjs` the shared table's key `timeLimits`)

### Requirement: A procedure call has a time limit
The request of a procedure call SHALL have a time limit in the browser: 30
seconds by default, counted from the moment the request is sent until its
answer's body is read whole, so a slow body counts too. A call waiting in a
`ui.Queue` behind another SHALL have no timer until its turn sends it, and
each call SHALL have a timer of its own. The procedure's payload entry MAY give
another limit as its last member, a whole number of milliseconds from 1 to
2^31-1, or `0` for no limit, which SHALL set no timer at all. An answer that
arrives within the limit SHALL win and clear its timer.

#### Scenario: Answer just before the limit
- **WHEN** a call of `app.save` is answered 100 ms before its limit
- **THEN** the handler goes on, no timer is left, and passing the limit later changes nothing, tells nothing and fires no event (`browser` `procedure.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Waiting in a queue
- **WHEN** two calls of a `ui.Queue` procedure are made and neither is answered
- **THEN** only the first has a timer; the second is sent when the first times out, with a full limit of its own, and times out 30 seconds after its send (`browser` `procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)

#### Scenario: A limit of the entry's own
- **WHEN** the entry of `app.save` ends with `100`, and the entry of another page's procedure with `0`
- **THEN** the first call times out at 100 ms, not before, and the second never times out and sets no timer, whatever time passes, ten minutes and 2^31-1 ms later included (`browser` `procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`)

#### Scenario: A body that never ends
- **WHEN** the answer's headers arrive and its body never ends
- **THEN** the call times out at the limit and its request's signal is aborted (`browser` `procedure.limit.test.mjs`: `an answer whose body never ends times out`)

#### Scenario: The helper alone
- **WHEN** `withTimeLimit` bounds a request that answers, one whose owner signal aborts, one that hangs and one with no limit
- **THEN** the timer is cleared at the answer and at the owner's abort, only the limit's own abort becomes the timeout's error, and no limit sets no timer (`browser` `procedure.limit.test.mjs`: `withTimeLimit bounds one request and leaves no timer`)

### Requirement: A form submission in place has a time limit
A form's submission in place SHALL have a time limit in the browser. A
submission without files SHALL have 30 seconds, or the form's declared limit
(the eighth member of its marker, `0` meaning none and setting no timer), in
total from its send until its answer is read whole. A submission with files,
whose body reports its progress, SHALL have 60 seconds without upload progress
while the body is sent, each progress event starting them again, and then the
answer's limit, 30 seconds or the declared one, from the moment the body is
fully sent; a body that never reports its end SHALL be bounded by the 60
seconds, also under a shorter declared limit, and a declared `0` SHALL lift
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
- **WHEN** a form's marker ends with `300`, and another's with `0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer and stays pending whatever time passes (`browser` `form.limit.test.mjs`: `a marker's limit of 300 ms fails then; 0 sets no timer`)

#### Scenario: Upload progress
- **WHEN** a submission with files reports progress every 50 seconds for 200 seconds, and then none for 60 seconds
- **THEN** it is still pending after the 200 seconds, nothing fails at 59.999 seconds without progress, and at 60 seconds it fails `timeout` and its request is aborted (`browser` `form.limit.test.mjs`: `files: upload progress keeps a submission going past 60 s; 60 s without progress ends it`)

#### Scenario: The body sent, no answer
- **WHEN** a submission with files has its body reported sent after 50 seconds and gets no answer
- **THEN** nothing fails until 30 seconds later, then it fails `timeout`; with the marker's `0` it never fails (`browser` `form.limit.test.mjs`: `files: once the body is sent the answer has 30 s, the marker's limit`)

#### Scenario: A body that never reports
- **WHEN** a submission with files and the marker's limit `300` reports neither progress nor its end
- **THEN** it is pending at 59.999 seconds and fails `timeout` at 60 seconds (`browser` `form.limit.test.mjs`: `files: a body that never reports progress or its end is bounded by 60 s, also under a shorter answer limit`)

#### Scenario: Through XMLHttpRequest
- **WHEN** a submission with files sent by `XMLHttpRequest` has no progress for 60 seconds, and 600 more seconds pass
- **THEN** it fails `timeout`, the request is aborted once and only one POST was sent (`browser` `form.limit.test.mjs`: `files: a submission through XMLHttpRequest that times out is aborted and never sent again`)

#### Scenario: No limit with files
- **WHEN** a submission with files of a form whose marker ends with `0` has no upload progress for 60 seconds, another has its body reported sent and gets no answer for ten minutes, and a third never reports progress
- **THEN** the first fails `timeout` at 60 seconds after its last progress, the second sets no timer after its body is sent, stays pending and reads its answer whenever it comes, and the third fails `timeout` 60 seconds from its start (`browser` `limit.rest.test.mjs`: `files under ui.NoLimit: 60 s without upload progress still fails the submission`, `files under ui.NoLimit: once the body is sent no answer timer runs`, `files under ui.NoLimit: a body that never reports progress is bounded by the 60 s from its start`)
