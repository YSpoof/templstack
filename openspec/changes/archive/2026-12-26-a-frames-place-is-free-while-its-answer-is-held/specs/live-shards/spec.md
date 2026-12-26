## MODIFIED Requirements

### Requirement: Requests caused by frames are bounded
A page SHALL have at most 4 requests caused by frames, of live shards and live
resources together, holding a place at once; further ones SHALL wait, in
document order, a resource's first. A frame's request SHALL hold its place
from its sending until it ends or its answer is held; a wait's request or a
refresh that replaces it before then SHALL keep that place until it ends or
its own answer is held. A frame that arrives while the instance's request is
under way (not waiting to be sent again) or its answer is held SHALL hold
none. A live resource's answer is not held: the request that follows one of
its requests for a frame that arrived meanwhile SHALL take over that request's
place.

#### Scenario: Restart with many shards
- **WHEN** a page with ten live instances reconnects to a restarted server and every generation moved
- **THEN** at most 4 of their requests are under way at any time and all ten are sent

#### Scenario: Held answers hold no place
- **WHEN** four live shards above a pressed button each hold the answer to a frame's request, three more frames arrive for each, and frames then name a fifth shard after the button and a live resource
- **THEN** the fifth shard's request and the resource's are sent at once; on the release the four held answers show and their follow-ups are sent as places are free, two at once, one follow-up each whatever the number of frames, and the newest content shows (`browser/test/runtime.livePlaces.test.mjs`: `held answers and the frames behind them hold no place; the release sends one follow-up each, four at a time`)

#### Scenario: Frames behind requests under way hold no place
- **WHEN** two shards have a frame's request under way, three more frames arrive for each, and frames then name three more shards
- **THEN** two of the three are sent at once and the third waits; it is sent when the first request ends, ahead of that shard's follow-up, which takes its turn in the queue as any other request, and each of the two shards asks once more (`browser/test/runtime.livePlaces.test.mjs`: `two requests under way with frames behind them leave two places`)

#### Scenario: Followed and waiting for its turn
- **WHEN** a second frame arrives while a shard's request is under way, frames for three other shards fill the places, and a third frame for the first shard then arrives
- **THEN** when the first shard's request ends it sends one request, not two (`browser/test/runtime.livePlaces.test.mjs`: `an instance that waits for its turn while its request is under way asks once more, not twice`)

#### Scenario: A click changes an argument or refreshes while the answer is held
- **WHEN** a live shard holds the answer to a frame's request for a press on a button, three more frames arrive, and the button's click changes an argument of the shard, or calls its `Refresh()`
- **THEN** the click's request drops the held answer and carries the frames: nothing follows it, all four places are free for other shards, and its answer shows (`browser/test/runtime.livePlaces.test.mjs`: `a click that changes an argument carries the frames of the held answer: no follow-up, every place free`, `a click that refreshes the shard carries the frames of the held answer: no follow-up, every place free`)

#### Scenario: Page released while its answers are held
- **WHEN** a page with four held answers and frames behind them is released, the press then ends, and the next page of the document opens its connection and gets a frame for five shards
- **THEN** the released page sends no follow-up, and the next page sends four requests at once (`browser/test/runtime.livePlaces.test.mjs`: `a page released while its answers are held sends no follow-up and leaves every place free`)

### Requirement: Refresh on a frame
A frame SHALL render every live instance of the named shard on the page again,
as `Refresh()` does, as polls do: without counting toward the busy mark and
without emptying navigation's cache. An instance with a request under way, one
whose answer is held included, SHALL NOT abort it for a frame. When that
request ends, the instance SHALL ask once more through the same queue,
whatever the number of frames, unless a newer request (a wait's, a refresh's,
another frame's) carried them or the instance was released. When it ends
during a debounced wait, the wait's request SHALL carry the frames, and they
are owed to the wait. An instance with a request queued SHALL send nothing
more. An instance whose last try got no answer and whose retry waits SHALL
send the frame's request at once, in the retry's place: the retry is dropped,
and no console line or failure results; a debounced shard sends it without the
delay. When a frame arrived during the try that failed and rests, the frame's
request in its place covers the one more that frame asked for: nothing follows
it. One whose retry is in flight counts as a request under way. An instance
that waits out a debounce SHALL send nothing for a frame, the wait's request
carrying it, and the frame is owed to the wait when no request is in flight
(under way and not waiting between two tries) as its turn comes: when the wait
ends without a request because the argument came back to the values of the
request last sent, the waiting request SHALL be sent after all, for the frame
is owed. With a request in flight the frame SHALL be followed once after that
request, as without the wait: a change back to the covered values sends
nothing and aborts nothing, and the follow-up is asked for at the request's
end. A wait's request that replaces the request in flight, or the one that
rests, SHALL carry the frame that was to follow the replaced request: nothing
is sent after it for that frame. Each frame's completion SHALL be reported
exactly once: that of a frame whose own request is sent when that request ends
or its answer is held, that of any other at once (requirement "Requests caused
by frames are bounded").

#### Scenario: Two instances
- **WHEN** a page places `cards` twice with different arguments and a frame for `tool.cards` arrives
- **THEN** each instance sends one request with its own arguments

#### Scenario: Frame during a request
- **WHEN** three frames arrive while a request of the instance is under way
- **THEN** that request is not aborted and exactly one more request follows it

#### Scenario: Lazy shard not seen
- **WHEN** a frame names a live shard placed with `Lazy` that has not loaded
- **THEN** no request is sent for it

#### Scenario: Frame while a retry waits
- **WHEN** a frame's request fails without an answer and another frame arrives 50 ms later
- **THEN** that frame's request is sent at once, the retry is never sent, the new content shows, the connection stays open and the console is silent (`browser` `retryTurn.ride.test.mjs`: `E: a live frame while a retry waits sends at once; the retry is dropped`)

#### Scenario: Frame while a retry is under way
- **WHEN** two frames arrive while a retry is in flight
- **THEN** the retry is not aborted, exactly one request follows it, and the content shows with the console silent (`browser` `retryTurn.ride.test.mjs`: `E: a live frame while a retry is under way follows it, once`)

#### Scenario: Frame during a try that rests
- **WHEN** two frames arrive while a request is in flight, the request fails without an answer, and a third frame arrives while its retry waits
- **THEN** the third frame's request is sent at once, in the retry's place, and no request follows it for the earlier frames; the content shows, the connection stays open and the console is silent (`browser/test/coveredOwed.test.mjs`: `4: a frame sent in a resting retry's place takes the follow-up an earlier frame asked for`)

#### Scenario: Frame while a debounced shard's retry waits
- **WHEN** a debounced live shard's frame request fails without an answer and another frame arrives 50 ms later
- **THEN** that frame's request is sent at once, without the delay, the retry is never sent, and the new content shows with the connection open and the console silent (`browser/test/coveredOwed.test.mjs`: `a frame while a debounced shard's retry waits is sent at once, without the debounce`)

#### Scenario: Frame during a debounced wait
- **WHEN** a frame arrives while a change of an argument of the shard waits out its debounce, and the argument then changes back to the values of the request last sent
- **THEN** the waiting request is sent after all, 200 ms after the frame's first request, its answer shows, no more requests follow and the connection stays open (`browser/test/coveredOwed.test.mjs`: `2: a live frame skipped for a debounced wait is sent when the change is undone`)

#### Scenario: Frame during a debounced wait while a request is in flight
- **WHEN** a frame's request for `a` is in flight, the argument changes to `b`, another frame arrives during the wait, and the argument changes back to `a`
- **THEN** nothing is sent and nothing is aborted by the change back; the frame's follow-up is sent at the request's end, 250 ms after the first, its answer shows, no more requests follow and the connection stays open (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait is followed once after it when the change is undone`)

#### Scenario: Frame carried by the wait's request
- **WHEN** a frame's request for `a` is in flight, the argument changes to `b`, another frame arrives during the wait, and the argument stays `b`
- **THEN** the request for `a` is aborted when the wait ends, the wait's request for `b` is sent at 300 ms and carries the frame, nothing follows it, and the connection stays open with the console silent (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait is carried by the wait's request`)

#### Scenario: Frame carried by the wait's request that rests
- **WHEN** the same frame arrives during the wait, the request for `a` in flight fails without an answer and rests, and the wait ends
- **THEN** the wait's request replaces the resting retry and carries the frame: nothing is sent after it, the content shows, the connection stays open and the console is silent (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait moves to the wait's request when that one rests`)

#### Scenario: Two frames carried by one request
- **WHEN** a frame's request is in flight, a change of an argument waits, another frame arrives during the wait, and the wait's request replaces the request in flight
- **THEN** the second frame is done as it arrives and holds no place, one place among the connection's requests is held, the first frame's, while the wait's request is under way, and the first frame is done once, when that request ends (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame's follow-up moved to a wait's request leaves one place held with it`)
