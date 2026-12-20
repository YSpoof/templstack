## MODIFIED Requirements

### Requirement: Debounced requests
For a shard registered with `ui.Debounce(d)`, a change of a signal argument
SHALL send the request only after `d` passed without a further change of
its signal arguments, with the values current then. The signal and the
bindings that read it SHALL update at once. `Pending()` SHALL be true from
the change until the answer for the latest values is shown. `Refresh()`, a
deferred or lazy load and polling SHALL NOT wait for the delay. A change of
an argument SHALL send nothing and end a waiting delay while a request of
the instance is queued, or while the latest request sent, under way or with
its answer shown, carries the current argument values: a refresh covers the
changes of its own turn, before or after the call. A change so covered SHALL
send nothing only when nothing is owed to its waiting delay. What arrives
during the wait (a poll that comes due, a shard shown while a poll was due (a
hidden document made visible), a live frame) is owed only when no request is
in flight, a request in flight being one under way and not waiting between
two tries: then the waiting request SHALL be sent although the values are
covered, and polling SHALL go on afterwards. With a request in flight, a poll
SHALL send nothing, the end of that request scheduling the next poll, and a
frame SHALL be followed once after that request, as without the wait: a change
back to the covered values then sends nothing and aborts nothing. A wait's
request that replaces the request in flight SHALL carry the frame that was to
follow the replaced request: nothing is sent after it for that frame, and each
frame's completion SHALL be reported exactly once. A request in flight that
fails and rests while a poll is due owes nothing to the wait: a change back
sends nothing, the retry carries the poll, and its end schedules the next.
`cancel` during a wait with a frame pending SHALL send the frame's follow-up at
the cancelled request's end, which the wait's request then replaces (one
redundant request). The argument values a shard remembers as
sent SHALL be those of a request whose answer will be shown or was shown: they
SHALL be forgotten before any request is aborted, by a request that replaces
it, `cancel`, `forget`, a ride and the release of the shard's owner, and by a
request refused as too large; a late answer of an aborted request SHALL NOT be
shown and SHALL remember nothing, and after any of these the same values SHALL
be sent again.

#### Scenario: Burst of keystrokes
- **WHEN** a visitor types `golang` into a field bound to the argument of a shard with a debounce of 300 ms, one key every 100 ms
- **THEN** one shard request is sent, 300 ms after the last key, carrying `golang`

#### Scenario: Spinner while typing
- **WHEN** the first key is typed
- **THEN** `results.Pending()` is true at once, and stays true until the answer for `golang` is shown

#### Scenario: Refresh skips the delay
- **WHEN** a handler runs `results.Refresh()` while a debounced change waits
- **THEN** one request is sent in the next flush and none when the delay would have ended

#### Scenario: A change and a refresh in one turn
- **WHEN** an effect or a handler sets an argument of a debounced shard and calls `results.Refresh()`, in either order
- **THEN** one request carrying the new value is sent at once, and none after the delay (`shard.refreshTurn.test.mjs`)

#### Scenario: A change after the refresh's turn
- **WHEN** a handler calls `results.Refresh()` and sets an argument in a later task
- **THEN** the refresh's request carries the old value, and one more carrying the new value follows the delay

#### Scenario: A change undone while waiting
- **WHEN** the argument changes and changes back to the values of the request last sent within the delay
- **THEN** no request is sent, and a request that failed is asked again when its values come back

#### Scenario: A poll due during the wait
- **WHEN** a shard with `ui.Every(5s)` and a debounce of 300 ms has its argument changed 100 ms before a poll would come due, and changed back 100 ms after the poll came due
- **THEN** the poll came due during the wait and sent nothing; the change back sends the waiting request at once, with the values covered, and polling goes on at the interval after it (`browser/test/coveredOwed.test.mjs`: `1: a poll skipped for a debounced wait is sent when the change is undone`)

#### Scenario: A hidden poll shown during the wait
- **WHEN** a poll comes due while the document is hidden, the document becomes visible during a debounced wait of the shard, and the argument changes back
- **THEN** the shown poll sent nothing during the wait; the change back sends the waiting request at once, and polling goes on at the interval after it (`browser/test/coveredOwed.test.mjs`: `1: a hidden poll shown during a debounced wait is sent when the change is undone`)

#### Scenario: Too large, then the values again
- **WHEN** a request for `v` is under way, an argument then takes a value too large for a request, and then `v` again
- **THEN** the request for `v` was aborted, the refusal is reported once, and `v` is sent again and shown (`browser/test/coveredOwed.test.mjs`: `3: a request aborted by one too large to send no longer covers its values`)

#### Scenario: A poll due while a request is in flight during the wait
- **WHEN** a shard with `ui.Every(5s)` and a debounce of 300 ms has a request for `a` in flight, its argument changes to `b`, a poll comes due during the wait, and the argument changes back to `a`
- **THEN** nothing is sent and nothing is aborted; the answer of `a` shows, and the next poll is sent at the interval after that request's end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait waits for that request when the change is undone`)

#### Scenario: A poll due while a request is in flight, the wait's request replaces it
- **WHEN** the same shard has a request for `a` in flight, its argument changes to `b`, a poll comes due during the wait, and the argument stays `b`
- **THEN** the request for `a` is aborted when the wait ends, the wait's request for `b` is sent and carries the poll, and the next poll is sent at the interval after its end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait is carried by the wait's request`)

#### Scenario: A poll due, the request in flight rests
- **WHEN** a poll comes due during a wait while a request for `a` is in flight, that request then fails without an answer, and the argument changes back to `a`
- **THEN** the change back sends nothing; the retry, 100 ms after the failure, carries the poll, and the next poll is sent at the interval after the retry's end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait is carried by its retry when it rests and the change is undone`)

#### Scenario: A cancel while a poll is due and a frame pending
- **WHEN** a poll comes due and a frame arrives during a wait while a request is in flight, and that request is cancelled before the wait ends
- **THEN** the cancelled request's end sends the frame's follow-up, which the wait's request then replaces (one redundant request); the frame is reported done once, at the end of the wait's request, and the next poll comes at the interval after it (`browser/test/coveredOwed.inFlight.test.mjs`: `a cancel during a wait with a poll due and a frame pending reschedules the poll and follows the frame once`)

#### Scenario: After a cancel, the values sent are sent again
- **WHEN** a page swap cancels the request in flight of a debounced shard in the layout and puts the destination's content in place, and the argument then changes to another value and back to the values of the cancelled request
- **THEN** the values are sent again after the delay, and the cancelled request's late answer is not shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a page swap cancels the request in flight, a change back to its values sends`)

#### Scenario: After a placement forgets the instance, the values shown are sent again
- **WHEN** a page swap puts the destination's content in place of a shard whose request for `1` was answered, and the argument then changes to `2` and back to `1`
- **THEN** a request for `1` is sent again after the delay and its answer is shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a page swap puts the destination's content in place, a change back to the values shown sends`)

#### Scenario: After the owner's release, a new instance sends the values sent
- **WHEN** a body swap releases the instance whose request for `1` is in flight and binds a new instance at the same place, and its argument changes to `2` and back to `1`
- **THEN** a request for `1` is sent again after the delay, the released instance's late answer is not shown, and the new one's answer is shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a body swap releases the instance, the new one at its place sends a change to the values sent`)

### Requirement: Polling
For a shard registered with `ui.Every(d)`, each instance on the page SHALL
render again its current interval after its last request ended, the first
time `d` later by a random part of up to a tenth of `d`. A request SHALL
never be sent by the timer while one of the instance is queued or under way.
A poll that comes due while a debounced wait of the instance runs and no
request of the instance is in flight SHALL be sent by the wait's request, and
when that wait ends without a request, since the argument came back to the
values of the request last sent, SHALL be sent at once. A poll that comes due
while a request is in flight SHALL send nothing: that request's end schedules
the next poll (Debounced requests).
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

