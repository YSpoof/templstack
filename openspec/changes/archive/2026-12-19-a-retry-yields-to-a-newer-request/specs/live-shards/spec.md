## MODIFIED Requirements

### Requirement: Refresh on a frame
A frame SHALL render every live instance of the named shard on the page
again, as `Refresh()` does, as polls do: without counting toward the busy
mark and without emptying navigation's cache. An instance with a request
under way SHALL send one more when it ends, instead of aborting it; one with
a request queued SHALL send nothing more. An instance whose last try got no
answer and whose retry waits SHALL send the frame's request at once, in the
retry's place: the retry is dropped, and no console line or failure results.
One whose retry is in flight counts as a request under way.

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
