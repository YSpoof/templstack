## ADDED Requirements

### Requirement: Hook requests have a time limit
Each request of the hooks `begin`, `sign` and `complete` SHALL have a time
limit of 30 seconds, from its send until its answer is read whole, whatever
`ui.TimeLimit` the form declares. Past it the request SHALL be aborted, the
uploads begun and not completed SHALL be aborted at the server through the
abort hook (none after a `begin`: nothing was begun), no submission SHALL be
sent, `Failed()` SHALL read `timeout`, `Pending()` SHALL end, and
`templstack:error` SHALL be dispatched with kind `form`, the form's name,
status 0 and reason `timeout`. A hook past its limit SHALL NOT be sent again.
A `sign` the runtime asked ahead, for a part that is not yet to be put, SHALL
keep its failure until the part that needs it: the other parts go on, and then
the submission fails `timeout`, the hook not sent again. An answer within the limit
SHALL win and clear its timer. A release of the page SHALL end a waiting hook
silently, with its timer cleared; the abort hook SHALL have no limit and no
signal, so that it outlives the page. The parts of a file SHALL keep their 60
seconds without upload progress ("Retries of a part").

#### Scenario: A hook without an answer
- **WHEN** a `begin`, a `sign` or a `complete` request has no answer
- **THEN** nothing happens at 29.999 seconds; at 30 seconds `Pending()` is false, `Failed()` is `timeout`, one `templstack:error` of kind `form` with status 0 and reason `timeout` is dispatched, no timer is left, the hook was sent once, and the uploads begun are aborted (no abort after a `begin`) (`browser` `formDirect.limit.test.mjs`: `a begin without an answer fails the uploads with timeout at 30 s`, `a sign ...`, `a complete ...`)

#### Scenario: A hook answered in time
- **WHEN** the `begin` is answered 100 ms before its limit
- **THEN** `sign` and `complete` follow, no timer is left, and nothing fails when the limit passes (`browser` `formDirect.limit.test.mjs`: `a hook answered just before its limit goes on and leaves no timer`)

#### Scenario: A release while a hook waits
- **WHEN** the page is released while the `complete` request waits
- **THEN** the timer is cleared, an abort request is sent, with no signal, and nothing is reported when the limit passes (`browser` `formDirect.limit.test.mjs`: `a release while a hook waits is silent, also after its limit's moment; the abort hook has no limit`)

#### Scenario: A sign ahead
- **WHEN** a file of five parts is uploaded, the `sign` for the fifth is asked ahead while the first four upload, and it has no answer
- **THEN** at 30 seconds the submission is still under way and `Failed()` is empty; once the first four parts are put the submission fails `timeout`, one abort is sent and `sign` was sent once (`browser` `formDirect.limit.test.mjs`: `a read-ahead sign past its limit is not sent again: the part that needs it fails the uploads with timeout`)

#### Scenario: A sign in the middle of a file
- **WHEN** a `sign` that a part needs has no answer
- **THEN** at 30 seconds the submission fails `timeout`, and the hooks sent are `begin`, `sign`, `abort` (`browser` `formDirect.limit.test.mjs`: `a sign past its limit in the middle of a file fails the uploads with timeout, sent once`)

#### Scenario: No timer outlives a hook
- **WHEN** a hook's fetch ignores the abort of a released page, or 50 submissions with direct uploads are made
- **THEN** no timer is left after the release, and no abort listener is left on the page (`browser` `formDirect.limit.test.mjs`: `no timer outlives its page, also when a hook's fetch ignores the abort`, `no abort listener is left after 50 submissions with direct uploads`)

## MODIFIED Requirements

### Requirement: Failed uploads
A part that failed for good, a collected header the answer lacks, or a 400
of sign or complete SHALL abort the uploads begun and not completed, show
the field error `could not be uploaded`, leave `Failed()` empty and send no
submission. A missing collected header SHALL also log a console error that
names it and the storage's CORS setting that exposes it. A hook that had no
answer read whole within its time limit is not one of these: it fails the
submission with `Failed()` `timeout` ("Hook requests have a time limit").

#### Scenario: Part fails for good
- **WHEN** a PUT is answered 500 four times
- **THEN** the field shows `could not be uploaded` and one abort request is sent

#### Scenario: Header not exposed
- **WHEN** a PUT answers 200 without the collected `ETag`, which the storage's CORS does not expose
- **THEN** the field shows `could not be uploaded` and the console names `ETag` and the CORS fix
