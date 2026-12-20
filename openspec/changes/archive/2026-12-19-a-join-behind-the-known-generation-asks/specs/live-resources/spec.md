## ADDED Requirements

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
nothing. A fill SHALL NOT overwrite the generation of a frame that waits for a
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

## MODIFIED Requirements

### Requirement: Live resources of kept layouts
A layout that shows a live resource the browser follows SHALL count in the frame digest by name and arguments, not by its value, on a page that names its visitor, in every form the browser follows (text, attribute, block); a read the browser does not follow, a resource that is not live and a page that names no visitor SHALL count with the value. A navigation in place that keeps such a layout SHALL ask again, once and quietly, for every set it shows when the destination holds another generation than the one the live connection knows current, and ask nothing when it holds that one.

#### Scenario: A moved value, the same frame
- **WHEN** two renders differ only in the value of a live resource a layout shows as text, as an attribute or as a block, for the same arguments and the visitor `v1`
- **THEN** their frame digests are equal; other arguments make them differ

#### Scenario: What stays in the digest
- **WHEN** the resource is not live, or the read is static, or the page names no visitor
- **THEN** a different value makes a different frame digest

#### Scenario: A destination of the same generation
- **WHEN** a region swap's destination holds generation 5, the one the kept layout listed
- **THEN** the layout keeps its value and no resource request is sent (`browser/test/navigate.regionLiveResource.test.mjs`: `a region swap whose destination holds the same generation of a kept layout's live resource asks nothing`)

#### Scenario: A destination of another generation
- **WHEN** a region swap's destination holds generation 9 while the connection knows 5, and its table does not bring the layout's set
- **THEN** the layout keeps its value, one request asks for every set shown (the layout's and the region's), and its answer replaces the values (`browser/test/navigate.regionLiveResource.test.mjs`: `a region swap whose destination holds another generation of a kept layout's live resource asks once, quietly, for every set it shows`)
