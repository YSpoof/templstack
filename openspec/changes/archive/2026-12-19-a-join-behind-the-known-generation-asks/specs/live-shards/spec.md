## ADDED Requirements

### Requirement: A live shard that joins behind the known generation asks once
The live connection SHALL know, of each name it lists, the generation current:
the one it listed at connect (the server compared it), at a change of its
names only for the names it did not know, then the latest a frame of the name
told. A name listed with 0 SHALL stay unknown until its frame. A live shard
instance that joins the connection (a page refresh, a navigation in place
that keeps the connection, a parent shard's answer that holds a nested live
shard, a block rendered in the browser) with another generation than the one
known SHALL ask once for its content, through the path a frame uses, so the
limit of requests caused by frames applies. It SHALL keep its render's
generation, so a late frame of that generation asks nothing; a frame whose
generation an instance already holds asks nothing of it. A join with the
known generation SHALL ask nothing. Nothing SHALL be asked while the
connection is down or the generation is unknown: the next connection lists
the generation and the server compares it. The answer to such an ask replaces
the content of the instance, not the instance, so no join follows it. Each
instance SHALL ask at most once per task.

#### Scenario: A refresh overtaken by a frame
- **WHEN** a frame of generation 8 arrives after a page refresh rendered `tool.cards` at 7, and the refresh swaps in
- **THEN** the old instance's request is cancelled, the new instance asks once, shows the answer, and the connection and its names stay (`browser/test/live.refreshRace.test.mjs`: `a refresh rendered before a frame asks once for the frame's generation`)

#### Scenario: An update held by the old instance
- **WHEN** the old instance's update is held by `detail.hold` of `templstack:beforeshard` while the swap happens
- **THEN** the new instance asks once and shows the answer (`live.refreshRace.test.mjs`: `a refresh rendered before a frame whose update the old instance held asks once`)

#### Scenario: A nested live shard
- **WHEN** a parent shard's answer holds a live shard rendered at 7 and a frame of 8 arrived after that render
- **THEN** the inner instance asks once with its own instance address and the page ends showing its answer (`live.refreshRace.test.mjs`: `a live shard in a parent's answer rendered before a frame asks once`)

#### Scenario: Joins with the generation known
- **WHEN** an instance joins with the generation listed at connect, or with the latest one framed
- **THEN** nothing is asked (`live.refreshRace.test.mjs`: `an instance that joins with the latest generation asks nothing`)

#### Scenario: A render ahead of its frame
- **WHEN** an instance joins with generation 9 while the known one is 8, and a frame of 9 arrives, then one of 10
- **THEN** the join asks once, the frame of 9 asks nothing, the frame of 10 asks, and a later join with 8 asks (`live.refreshRace.test.mjs`: `an instance rendered ahead of its frame asks once, and the late frame nothing`)

#### Scenario: A load and a rename
- **WHEN** a page loads, then a navigation lists a name new to the connection with its generation, then an instance joins with the generation a frame told
- **THEN** none of them asks, and the names update lists each name's generation (`live.refreshRaceKnown.test.mjs`: `a page load, a navigation to other names and a join at the known generation ask nothing`)

#### Scenario: A merged frame
- **WHEN** the server sent one frame of generation 9 for a name whose generation 8 was never framed, and an instance rendered at 8 joins
- **THEN** it asks once (`live.refreshRaceKnown.test.mjs`: `a render at a generation whose frame the server merged into a later one asks once`)

#### Scenario: A page fetched ahead
- **WHEN** 600 frames of a name arrive and a page fetched ahead 25 s earlier is then shown
- **THEN** its instance asks once (`live.refreshRaceKnown.test.mjs`: `a page fetched ahead and shown after 600 frames of its name asks once`)

#### Scenario: An answer that beats its frame
- **WHEN** a `RefreshPage` answer holds two instances at 8 before the frame of 8, then a frame of 9 arrives
- **THEN** each instance asks once at the join, the frame of 8 asks nothing, the frame of 9 asks one request per instance (`live.refreshRaceKnown.test.mjs`: `a refresh whose answer beat its frame asks once per instance; the frame asks nothing`)

#### Scenario: A frame that beats its answer
- **WHEN** a frame of 8 arrives, two instances send their requests, and the answer then swaps in at 8
- **THEN** nothing more is asked (`live.refreshRaceKnown.test.mjs`: `a refresh whose frame beat its answer, the answer current, asks nothing`)

#### Scenario: No loop
- **WHEN** the ask of a live parent shard is answered with content holding a live shard that joins anew
- **THEN** each instance asks once, the inner one again inside its parent's answer, and late frames of their generations ask nothing (`live.refreshRaceKnown.test.mjs`: `asks that joins cause end: a live parent and a live shard inside it`)

#### Scenario: A navigation in place
- **WHEN** a region swap keeps the connection and the destination's live shard was rendered at 7 after a frame of 8 the old region took, or at 8
- **THEN** it asks once at 7 and nothing at 8, and the connection and its names stay (`browser/test/live.refreshRaceRegion.test.mjs`: `a region rendered at 7 after a frame of 8 the old region took asks 1 more`, `a region rendered at 8 after a frame of 8 the old region took asks 0 more`)

#### Scenario: A render of an outage that joins before the connection is made again
- **WHEN** the connection is lost and a render made meanwhile joins before the connection is made again
- **THEN** nothing is asked, the new connection lists its generation, and a frame of another generation asks once (`browser/test/live.refreshRaceOutage.test.mjs`: `a render of the outage that joins before the connection is made again is listed with its generation`)

#### Scenario: A render of an outage that joins after
- **WHEN** a render made during the outage joins after the connection was made again and listed its names
- **THEN** it asks once, and shows the answer (`live.refreshRaceOutage.test.mjs`: `a render of the outage that joins after the connection was made again asks once`)
