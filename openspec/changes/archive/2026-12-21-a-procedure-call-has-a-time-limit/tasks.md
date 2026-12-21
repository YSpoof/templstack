# Tasks

## 1. Declaration and payload

- [x] 1.1 `ui.TimeLimit(d)` and `ui.TimeLimit(ui.NoLimit)` travel last in the entry in whole milliseconds, `-1` for none, nothing for the default; `TimeLimit(-1ns)` is `TimeLimit(NoLimit)` (`ui` `TestTimeLimitInPayload`)
- [x] 1.2 A limit out of range and a second `ui.TimeLimit` panic at declaration, naming the procedure, and register nothing (`ui` `TestTimeLimitRefused`)
- [x] 1.3 The table's valid whole numbers are those a declaration accepts, and `NoLimit` travels as the table's `noLimit` (`ui` `TestSharedTimeLimits`, `browser/testdata/procedures.json`)
- [x] 1.4 `TimeLimit` and `NoLimit` are exported (`ui` `TestExportedNames`)

## 2. The entry in the browser

- [x] 2.1 The entry's limit is read, the default is 30000, and an entry that is malformed in its limit is refused (`browser/test/procedure.limit.test.mjs`: `call limits follow the shared table`; `browser/test/singleflight.declare.test.mjs`, `browser/test/stream.restart.test.mjs`: the `limit` member; `browser/test/runtime.events.test.mjs`: the shared table's key `timeLimits`)
- [x] 2.2 A binding with another limit than an earlier entry of the page is skipped, and malformed limits skip their binding (`browser/test/procedure.limit.test.mjs`: `an entry that gives a procedure a second time limit skips its binding`; `browser/test/runtime.policy.test.mjs`: `a procedure entry of another form skips its binding`)

## 3. The limit

- [x] 3.1 A call without an answer fails with `timeout` at its limit: `Failed()`, one `templstack:error`, the handler stops, no timer left (`browser/test/procedure.limit.test.mjs`: `a call without an answer fails with timeout once its limit passes, and its handler stops at the call`)
- [x] 3.2 An answer before the limit wins and clears the timer (`browser/test/procedure.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)
- [x] 3.3 A call waiting in a queue has no timer and each call has its own (`browser/test/procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)
- [x] 3.4 `ui.Drop` accepts calls again after a timeout (`browser/test/procedure.limit.test.mjs`: `drop: a call made after one timed out is sent`)
- [x] 3.5 An optimistic value over a call that timed out ends (`browser/test/procedure.limit.test.mjs`: `an optimistic value over a call that timed out goes back to the value before the guess`)
- [x] 3.6 The entry's own limit and `-1` (`browser/test/procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`)
- [x] 3.7 A body that never ends times out (`browser/test/procedure.limit.test.mjs`: `an answer whose body never ends times out`)
- [x] 3.8 A release, also at the limit's moment, and `ui.Latest` replacing a call stay silent and leave no timer (`browser/test/procedure.limit.test.mjs`: `a call whose page is released before its limit, or in the same moment, tells nothing`, `latest: a replaced call's limit never reports`)
- [x] 3.9 A leave handler's call has the limit and ends silently after its page was released (`browser/test/procedure.limit.test.mjs`: `a leave handler's call outlives its page until its limit, then its request is aborted silently`)
- [x] 3.10 `withTimeLimit` clears its timer at the answer and the owner's abort, and only its own abort becomes the timeout (`browser/test/procedure.limit.test.mjs`: `withTimeLimit bounds one request and leaves no timer`)

## 4. Docs

- [x] 4.1 `docs/timelimits.md`, `docs/server.md` (`Failed()` texts), `docs/reference.md` (the limits table and the `templstack:error` status) and `docs/expressions.md` ("Procedure calls": a failed call stops the handler, statements after `.Call()` may never run) say the same: no test, read against the code
