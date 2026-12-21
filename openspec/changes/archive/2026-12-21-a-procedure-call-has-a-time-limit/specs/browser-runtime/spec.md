## ADDED Requirements

### Requirement: A procedure call has a time limit
The request of a procedure call SHALL have a time limit in the browser: 30
seconds by default, counted from the moment the request is sent until its
answer's body is read whole, so a slow body counts too. A call waiting in a
`ui.Queue` behind another SHALL have no timer until its turn sends it, and
each call SHALL have a timer of its own. The procedure's payload entry MAY give
another limit as its last member, a whole number of milliseconds from 1 to
2^31-1, or `-1` for no limit, which SHALL set no timer at all. An answer that
arrives within the limit SHALL win and clear its timer.

#### Scenario: Answer just before the limit
- **WHEN** a call of `app.save` is answered 100 ms before its limit
- **THEN** the handler goes on, no timer is left, and passing the limit later changes nothing, tells nothing and fires no event (`browser` `procedure.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Waiting in a queue
- **WHEN** two calls of a `ui.Queue` procedure are made and neither is answered
- **THEN** only the first has a timer; the second is sent when the first times out, with a full limit of its own, and times out 30 seconds after its send (`browser` `procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)

#### Scenario: A limit of the entry's own
- **WHEN** the entry of `app.save` ends with `100`, and the entry of another page's procedure with `-1`
- **THEN** the first call times out at 100 ms, not before, and the second never times out and sets no timer, whatever time passes (`browser` `procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`)

#### Scenario: A body that never ends
- **WHEN** the answer's headers arrive and its body never ends
- **THEN** the call times out at the limit and its request's signal is aborted (`browser` `procedure.limit.test.mjs`: `an answer whose body never ends times out`)

#### Scenario: The helper alone
- **WHEN** `withTimeLimit` bounds a request that answers, one whose owner signal aborts, one that hangs and one with no limit
- **THEN** the timer is cleared at the answer and at the owner's abort, only the limit's own abort becomes the timeout's error, and no limit sets no timer (`browser` `procedure.limit.test.mjs`: `withTimeLimit bounds one request and leaves no timer`)

### Requirement: A call past its time limit fails with timeout
When the time limit of a call passes before its answer was read whole, the
runtime SHALL abort the request, which cancels the server function's
`cx.Context()`, and SHALL fail the call with the reason `timeout`, as a
`network` failure does in every other respect: `Failed()` SHALL read
`timeout`, `templstack:error` SHALL be dispatched with kind `procedure`, the
procedure's name, status 0 and reason `timeout`, the handler SHALL stop at the
`.Call()` as for any failed call (reported in the console once), an optimistic
value over the call SHALL end, a `ui.Drop` procedure SHALL accept calls again,
a `ui.Queue` procedure SHALL send its next call, and `Pending()` SHALL be
`false` once no other call is under way. The call SHALL NOT be sent again: its
outcome is unknown, as for `network`, and the server may have run it.

#### Scenario: A call without an answer
- **WHEN** a call of `app.save` has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds; at 30 seconds the request is aborted, `Failed()` reads `timeout`, `Pending()` is false, one `templstack:error` with `{ kind: "procedure", name: "app.save", status: 0, reason: "timeout" }` is dispatched, the statements after the call did not run, the console holds one `templstack: handler c.0 failed` line and no timer is left (`browser` `procedure.limit.test.mjs`: `a call without an answer fails with timeout once its limit passes, and its handler stops at the call`)

#### Scenario: Drop after a timeout
- **WHEN** a call of a `ui.Drop` procedure is made, a second click is dropped, the first call times out and the button is clicked again
- **THEN** one request was sent before the timeout, the event was dispatched once, and the new click's request is sent (`browser` `procedure.limit.test.mjs`: `drop: a call made after one timed out is sent`)

#### Scenario: Queue after a timeout
- **WHEN** the first of two calls of a `ui.Queue` procedure times out
- **THEN** the second is sent at once and `Pending()` stays true until it ends too (`browser` `procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)

#### Scenario: An optimistic value
- **WHEN** a handler guesses `"guess"` with `Optimistic` and calls a procedure that never answers
- **THEN** the shown value is `guess` until the limit and the value from before the guess after it, and one event is dispatched (`browser` `procedure.limit.test.mjs`: `an optimistic value over a call that timed out goes back to the value before the guess`)

### Requirement: An abort by the runtime stays silent past the limit
A call stopped by its page's release or by `ui.Latest` replacing it SHALL end
silently as before, also when its limit's moment passes afterwards or at the
same moment: an abort of the call's own signal SHALL NEVER
become a `timeout`, and no timer SHALL outlive its request.

#### Scenario: Released before or with the limit
- **WHEN** the page of a call is released before its limit, or in the same moment as the limit passes
- **THEN** the request is aborted, the timer is cleared at the abort, and no event, console line or `Failed()` text results (`browser` `procedure.limit.test.mjs`: `a call whose page is released before its limit, or in the same moment, tells nothing`)

#### Scenario: A replaced call's limit
- **WHEN** a call of a `ui.Latest` procedure is replaced by a second call half a limit later, and the first call's limit passes
- **THEN** the first request was aborted and its timer cleared at the replacement, nothing is reported when its moment passes, the second call's answer is used, and no timer is left (`browser` `procedure.limit.test.mjs`: `latest: a replaced call's limit never reports`)

### Requirement: A leave handler's call has the time limit
A procedure call made by a leave handler SHALL have the time limit as any
call. Once its page is released, the request SHALL be aborted when the limit
passes and the call SHALL end silently as the requirement "Calls of leave
handlers survive the release" says: no event, no console line and no
`Failed()` text.

#### Scenario: Aborted after the swap
- **WHEN** a leave handler's call has no answer, its page was left after the leave wait, and the limit passes
- **THEN** the request is not aborted until the limit, is aborted then, and nothing is reported and `Failed()` stays empty (`browser` `procedure.limit.test.mjs`: `a leave handler's call outlives its page until its limit, then its request is aborted silently`)

## MODIFIED Requirements

### Requirement: Procedure entries are checked
The runtime SHALL accept as a procedure's payload entry only a non-empty name,
or a pair of a non-empty name and `drop`, `latest` or `queue`, or `null`, the
zero procedure (A zero handle reads at rest), and these forms MAY end with
the time limit: a whole number of milliseconds from 1 to 2^31-1, or `-1`; the
policy is written before it then (`overlap` for the default one). It SHALL
skip, with a console error, a binding whose entry has another form (a limit of
0, below -1, above 2^31-1 or not a whole number, a limit not in last place or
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
- **WHEN** a payload holds `["p","drop",0]` or `["p","overlap",-2]` for a procedure
- **THEN** the binding is skipped, no request is sent and the console names it (`browser` `runtime.policy.test.mjs`: `a procedure entry of another form skips its binding`)

#### Scenario: Two time limits on one page
- **WHEN** one binding gives `app.save` the entry `["app.save","overlap",100]` and another on the same page `"app.save"`
- **THEN** the second binding is skipped and the console says `time limit 100 on this page, not 30000` (`browser` `procedure.limit.test.mjs`: `an entry that gives a procedure a second time limit skips its binding`)

#### Scenario: The table's entries
- **WHEN** the entries of the table's `timeLimits` are read, with the limit left out or not
- **THEN** a valid entry reads its limit (the default 30000 when none) and an invalid one is refused with `procedure expected` (`browser` `procedure.limit.test.mjs`: `call limits follow the shared table`; `singleflight.declare.test.mjs`, `stream.restart.test.mjs`: the entry's `limit` member; `runtime.events.test.mjs` the shared table's key `timeLimits`)
