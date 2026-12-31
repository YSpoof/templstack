## MODIFIED Requirements

### Requirement: A frame refreshes the shown sets once, quietly
The browser SHALL list a live resource a page shows with the generation of its table (`0` when the table holds none, and after another tab's news of a session change until the name's next frame, capability `live-shards`); a frame `["resource", NAME, GEN]` SHALL make it send one ordinary `POST /_templstack/resource/NAME` with every set it shows. The refresh SHALL be quiet: `Pending()` SHALL not show it; a failure SHALL show in `Failed()` and keep the values. At most one request of a name SHALL run at a time: frames that arrive during a refresh under way SHALL cause one more request after it, and a mutation's refresh of the name (`ui.Refreshes`) SHALL follow it too, the newest request winning and a rider older than the frame's request dropped.

#### Scenario: One request for the shown sets
- **WHEN** a page shows `queue.rows` for 1 and 2 at generation 5 and a resource frame arrives
- **THEN** the page listed `{"shards":{},"resources":{"queue.rows":5}}`, one request carries `[["1"],["2"]]`, `Pending()` stays false and the answer replaces both values

#### Scenario: Frames during a refresh
- **WHEN** three frames arrive while one request is under way
- **THEN** there is one request at a time; after its answer one more follows, and the page shows its answer

#### Scenario: A failed refresh
- **WHEN** the answer of the refresh is 500
- **THEN** `Failed()` reads `status 500` and the values shown are kept

#### Scenario: A frame during a mutation
- **WHEN** a frame arrives while a call declared with `ui.Refreshes(queue.rows)` is under way, and the call's answer carries riders
- **THEN** the riders, older than the frame's request, are dropped; the frame's answer lands, then the mutation's refresh follows, never beside it, and the page shows its answer

#### Scenario: A frame after the riders landed
- **WHEN** the riders have landed and a frame arrives
- **THEN** one request follows

### Requirement: A live resource that joins or is filled behind the known generation asks once
The live connection SHALL know the generation current of each live resource
it lists as of a live shard (the one listed at connect, at a change of its
names only for names it did not know, then the latest frame's; a name listed
with 0 unknown). A live resource binding that joins with another generation
than the one known, or whose resource a render (a navigation's region, a
shard's answer, a page refresh) filled with another one, SHALL ask once,
through the path of a resource frame, for every set shown, quietly. Nothing
SHALL be asked while the connection is down or the generation is unknown. The
member SHALL keep its render's generation, so a late frame of it asks
nothing, unless it is the name's first since another tab's news of a session
change (capability `live-shards`, "Asking every live part after news"). A fill SHALL NOT overwrite the generation of a frame that waits for a
mutation's answer. A fill and the bindings that join with it SHALL compare
once: one request per member per task.

#### Scenario: A refresh overtaken by a frame
- **WHEN** a frame of generation 6 arrives after a page refresh rendered `queue.rows` at 5, and the refresh swaps in
- **THEN** the new page asks once, shows the answer, and the connection stays (`browser/test/live.refreshRace.test.mjs`: `a live resource of a refresh rendered before a frame asks once`)

#### Scenario: A fill while the frame's request is under way
- **WHEN** a fill rendered at 5 lands while the request of the frame of 6 is under way
- **THEN** that request's answer shows and no other is sent (`browser/test/live.refreshRaceResource.test.mjs`: `a fill rendered before a frame, the frame's refresh under way, ends at the frame's`)

#### Scenario: A fill behind a second frame
- **WHEN** a fill rendered at 6 lands after a frame of 7 that followed a request under way
- **THEN** one request asks for the frame's generation after that request ends, and the page shows its answer (`live.refreshRaceResource.test.mjs`: `a fill rendered before a frame that followed a refresh under way asks once for the frame's`)

#### Scenario: A frame held for a mutation
- **WHEN** a fill rendered at 5 lands while a frame of 6 is held for a mutation that rides the resource, and the mutation's answer carries generation 5
- **THEN** one request then asks for the frame's generation (`live.refreshRaceResource.test.mjs`: `a fill rendered before a frame held by a mutation asks once for the frame's`)

#### Scenario: A fill and a binding
- **WHEN** a fill of another generation brings one set while the kept binding shows another, and the page shows a binding of its own for the same name
- **THEN** one request carries every set shown (`live.refreshRaceResource.test.mjs`: `a fill of another generation, one set shown it did not bring, a binding of its own, asks exactly once`)

#### Scenario: Two bindings of a new page
- **WHEN** a new page's fill of another generation is read by two bindings
- **THEN** one more request is sent (`live.refreshRaceResource.test.mjs`: `a new page's fill of another generation that two bindings read asks exactly once`)

#### Scenario: A fill of the newest generation
- **WHEN** a fill holds the generation the connection knows current
- **THEN** nothing is asked (`live.refreshRaceResource.test.mjs`: `a fill of the newest generation asks nothing`)

#### Scenario: A fill ahead of its frame
- **WHEN** a fill of generation 9 lands while the known one is 5, then frames of 9 and 10 arrive
- **THEN** the fill asks once, the frame of 9 asks nothing, the frame of 10 asks (`live.refreshRaceResource.test.mjs`: `a fill ahead of its frame asks once, and the late frame nothing`)

### Requirement: A frame waits for the mutation that rides its resource
A frame for a live resource that arrives while a call or a submission in
place that rides the resource is under way SHALL wait for its answer, with
no request meanwhile. The answer's generation SHALL settle it when it is the
frame's and no frame for another tab's news of a session change (capability
`live-shards`) waits with it, since the mutation may have read under the old
session; otherwise, once no mutation rides the name, the page SHALL ask once,
quietly, for every set it shows, the landed ones too, with the name's
refresh. A call that fails, and a submission that fails, SHALL release the frame:
one quiet request. A frame that
arrives after riders without a generation landed SHALL ask once.

#### Scenario: A frame during a call
- **WHEN** a frame arrives while a call that rides `queue.rows` is under way, and the answer carries riders without a generation
- **THEN** no request is sent while the call is under way, the riders land, and one request then asks for every set shown

#### Scenario: A call that fails
- **WHEN** a frame arrives while such a call is under way and the call fails
- **THEN** one quiet request is sent after it, and `Pending()` does not show it

#### Scenario: A frame after the riders landed
- **WHEN** riders without a generation have landed and a frame arrives
- **THEN** one request is sent

#### Scenario: A form's submission
- **WHEN** a frame arrives while a submission in place that rides the resource is under way, and the stay carries the frame's generation; and when it fails
- **THEN** the stay settles the frame with no request, and the failure asks once

#### Scenario: News during a call
- **WHEN** a frame for another tab's news arrives while a call that rides `queue.rows` is under way, and the answer carries riders of that generation
- **THEN** the riders land and one request then asks for every set shown (`browser/test/live.resource.test.mjs`: `another tab's news during a mutation: its riders, read under the old session, land, then the page asks`)

#### Scenario: Two tabs
- **WHEN** two tabs show a live resource and one clicks the button whose procedure invalidates and refreshes it
- **THEN** both show the new count with no page load, the clicking tab made no resource request, the other made one, and nothing is asked while nothing changes
