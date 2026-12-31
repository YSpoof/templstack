# live-resources Specification

## Purpose

TBD - created by archiving change live-resources. Update Purpose after archive.

## Requirements

### Requirement: Live resources
`ui.Live(options...)` SHALL be accepted on a resource, with the options of a
live shard (`ui.Audience`, `ui.Reconnect`); the resource's capture SHALL
carry the word `live`, after `debounce`. A resource created without it is
not live.

#### Scenario: Words of a capture
- **WHEN** a resource is created with `ui.Live()`, another with `ui.Debounce(300*time.Millisecond)` and `ui.Live(...)`, and a third with neither
- **THEN** their words are `live`, `debounce=300` and `live`, and none

#### Scenario: A resource without Live
- **WHEN** a resource is created without `ui.Live`
- **THEN** it is not a live resource

### Requirement: Invalidating a live resource
`ui.Invalidate(it)` and `ui.InvalidateFor(it, audience)` SHALL take a shard
or a resource. The call SHALL mark the open pages that listed the resource
and write a frame `["resource", NAME, GEN]` to them; `InvalidateFor` SHALL
reach only those of the audience, the audience the one `ui.Audience` gives
at connect. A resource and a shard of one name SHALL be apart: each has its
own generations, its own listeners, its own rate rule (one frame per key
every 100 ms, the last call followed by one) and its own `ui.Reconnect`
bound.

#### Scenario: A resource and a shard of one name
- **WHEN** a live resource and a live shard are both named `uiLiveResTest.same`, each with one listener, and `ui.Invalidate` is called for the resource, then for the shard
- **THEN** the resource's listener gets one frame the first time and the shard's none, and the shard's listener gets one the second time and the resource's none

#### Scenario: An audience
- **WHEN** pages of the audiences `a1`, `a2` and of none listen to a live resource and `ui.InvalidateFor(res, "a1")` is called
- **THEN** only the page of `a1` is marked, with the generation for `a1`

#### Scenario: The rate rule per key
- **WHEN** a resource and a shard named `x.a` are invalidated in one instant, and the resource twice more within 100 ms
- **THEN** each key's first frame is written at once, the two more calls are held to one trailing frame after 100 ms, and the shard gets nothing more

#### Scenario: The reconnect bound of a resource
- **WHEN** an open frame is built for the key of a resource created with `ui.Reconnect(2*time.Second)`
- **THEN** its bound is 2000 ms, and for the shard key of the same name it is the default bound

### Requirement: A resource that is not live
`ui.Invalidate` of a resource that is not live, `ui.InvalidateFor` of one
that is not live, of a live one without an `ui.Audience`, and of one with
an empty audience SHALL be mistakes, reported as for a shard (`live-shards`,
"Invalidate on a shard that is not live"): a panic in development mode and
in tests naming the resource, a log line once per message and one call of
the error hook otherwise.

#### Scenario: Not live
- **WHEN** `ui.Invalidate(plain)` or `ui.InvalidateFor(plain, "a1")` is called in development for a resource `uiLiveResTest.plain` created without `ui.Live`
- **THEN** it panics with `resource "uiLiveResTest.plain" is not live` and, for `Invalidate`, a mention of `ui.Live`

#### Scenario: No audience
- **WHEN** `ui.InvalidateFor` is called for a live resource created without `ui.Audience`
- **THEN** it panics with `resource "uiLiveResTest.same" has no audience`

#### Scenario: Empty audience
- **WHEN** `ui.InvalidateFor(res, "")` is called for a live resource with an audience
- **THEN** it panics with `the audience for resource "uiLiveResTest.mine" is empty`

### Requirement: The connection lists resources
The connection body SHALL list the live resources a page shows as `"resources": {NAME: GEN}`, GEN the generation the page holds; the body SHALL still need `shards`. A `resources` member that is no object, a generation below zero and a name twice SHALL get 400. The 64 names of a connection SHALL count shards, resources and events together. The open frame SHALL name the resources kept, as its sixth element, and the names frame of an update that lists resources SHALL name them last (six elements); an update without `resources` SHALL get the names frame of five. A resource listed with a generation other than the current one, for the audience the resource's chain gives, SHALL get one frame `["resource", NAME, GEN]` after the open frame (or after the names frame), and no more.

#### Scenario: A frame for a listed resource
- **WHEN** a connection keeps `uiLiveResTest.same` as a resource and a shard, and each is invalidated in turn
- **THEN** the lines are `["resource","uiLiveResTest.same",GEN]` and `["refresh","uiLiveResTest.same",GEN]`, and nothing more within 300 ms

#### Scenario: A stale generation
- **WHEN** a connection lists `uiLiveResConn.open` with generation 0
- **THEN** the open frame is followed by one `["resource","uiLiveResConn.open",GEN]` with the current generation, and no other frame

#### Scenario: Too many names
- **WHEN** a body lists 30 shards, 30 resources and 5 events, or 65 resources
- **THEN** the answer is 400; with 30 shards, 30 resources and 4 events it is 200

#### Scenario: A malformed resources member
- **WHEN** a body has `"resources":[]`, `"resources":{"a":-1}`, `"resources":{"a":1,"a":2}`, or has `resources` and no `shards`
- **THEN** the answer is 400

#### Scenario: An update that adds a resource
- **WHEN** an update of the names lists `uiLiveResConn.open` with generation 0, then another update lists none
- **THEN** the first writes `["names",[],[],30000,TOKEN,["uiLiveResConn.open"]]` and then the resource's frame; later invalidations write resource frames; the second writes the five-element names frame

#### Scenario: An audience at connect
- **WHEN** two connections of the accounts `r1` and `r2` list a resource with an audience, and `ui.InvalidateFor(res, "r1")` is called
- **THEN** `r1`'s connection gets the resource frame with the generation for `r1` and `r2`'s gets none

#### Scenario: The kept names of a client of uitest
- **WHEN** `uitest` connects a page with `Listening(Visits)` and `Listening(Mine)`
- **THEN** the kept resources are `fixture.mine` and `fixture.visits`, no frame waits, and an invalidation of `Visits` gives a frame of kind `resource`

### Requirement: Who may list a resource
A resource SHALL be kept only when it is a live resource and the visitor's request passes the resource's own middleware (the chain of the package that created it, run once with an empty body at the resource's endpoint path). A resource the chain refuses, a resource that is not live, an unknown name and the name of a live shard SHALL be left out alike, with no frame and no sign of the difference.

#### Scenario: Refused, unknown and not live
- **WHEN** a connection lists an open live resource, a guarded one while signed out, one that is not live, an unknown name and a shard's name
- **THEN** the open frame keeps only the open one, and the guarded one's chain ran once with `resourcePath+NAME` and an empty body

#### Scenario: Signed in
- **WHEN** the same visitor signs in and lists the guarded resource
- **THEN** the open frame keeps it

#### Scenario: A refused resource in uitest
- **WHEN** `uitest` lists a guarded resource as a visitor the middleware refuses, then as a member
- **THEN** the first keeps none (an empty list, not none) and gets no frame; the member keeps it and gets the frame of generation 0

### Requirement: A page's table holds the generation of a live resource
A page's table SHALL hold, as member `l`, `[[NAME, GEN]...]`, the generation of each live resource a consumer read in the render, read for the render's audience once per render and before the first run of any set of that resource, so that a change during the render is told by a frame. The same SHALL hold for a shard's answer and for the frame document of a view navigation (the generation is read before its reads). A read no consumer made SHALL carry none.

#### Scenario: Before the runs
- **WHEN** a page reads sets `a`, `b`, `a` of a live resource whose every run moves its generation
- **THEN** the table holds the generation from before the first run, and the generation after the page is different

#### Scenario: A read no consumer made
- **WHEN** a page reads a live resource with a plain context
- **THEN** its table holds no generation for it

#### Scenario: A shard's answer
- **WHEN** a shard that reads a live resource as a consumer is rendered by its endpoint
- **THEN** the answer's table holds the generation from before the read

#### Scenario: A view navigation
- **WHEN** a view navigation's frame document is answered for reads of a live resource
- **THEN** it holds the generation from before its reads, also when the layout reads another set during the render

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

### Requirement: Live resources and the lifetime of a connection
After a loss the browser SHALL list the generation of the last frame it saw of each resource, and a resource that moved meanwhile SHALL be asked for once. A hidden page SHALL hold no connection and ask nothing; shown, it SHALL list the generations it holds and ask once for each resource that moved. Only the page's own cache SHALL join the connection: a cache that does not ask through the page's fetch (a view check's scratch cache) SHALL never list a resource.

#### Scenario: After a loss
- **WHEN** a frame of generation 9 landed and the connection is lost and made again
- **THEN** the new body lists `queue.rows` at 9, and a frame of 12 on it causes a second request

#### Scenario: A hidden page
- **WHEN** the page is hidden and then shown
- **THEN** no resource request is sent while hidden, and the new body lists `queue.rows` at 5

#### Scenario: A scratch cache
- **WHEN** a resource is read through a cache whose fetch refuses every request
- **THEN** no connection request is sent; through a cache of the page's fetch, one lists the resource at generation 0

### Requirement: Live resources of kept layouts
A layout that shows a live resource the browser follows SHALL count in the frame digest by name and arguments, not by its value, on a page that names its visitor, in every form the browser follows (text, attribute, block); a read the browser does not follow, a resource that is not live and a page that names no visitor SHALL count with the value, as SHALL a span or block body that captures a signal the server set or a form whose outcome the page shows (capability `client-navigation`, requirement "Where a layout's URL state still counts"). A navigation in place that keeps such a layout SHALL ask again, once and quietly, for every set it shows when the destination holds another generation than the one the live connection knows current, and ask nothing when it holds that one.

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

### Requirement: A rider holds the generation of its answer
The browser SHALL read the member `live` of a mutation's answer, and a set
of a live resource whose item lands from the answer SHALL make its name hold
the answer's generation, as after a fill from member `l`, unless a refresh of
the page's own was asked for it after the rider left; a frame of the held
generation SHALL ask nothing, a newer one SHALL ask once for every set shown,
quietly, and after a loss the page SHALL list the generation the rider
brought. A live refresh of the same generation as the rider's SHALL not make
the rider older (both read after the same invalidation, the rider after the
mutation too); a refresh of the page's own, asked after the rider left,
SHALL win over it whatever its generation. A rider SHALL clear `Failed()` as
its own request would, and a rider for a set the page stopped showing SHALL
land in the cache, where nothing shows it. A malformed member `live` SHALL
fail the call and land nothing.

#### Scenario: The frame of the mutation's own invalidation
- **WHEN** a call's answer carries the riders of `queue.rows` with generation 9, then a frame of generation 9 arrives, then one of generation 10
- **THEN** the riders show with no resource request, the first frame asks nothing, the second one asks once for the shown sets, and `Pending()` stays false

#### Scenario: A loss
- **WHEN** the connection is lost and made again after such an answer
- **THEN** the page lists the resource at generation 9

#### Scenario: A frame before the rider lands
- **WHEN** the frame of generation 9 arrives while the call is under way and the answer then carries riders with generation 9
- **THEN** no resource request is sent and the riders show

#### Scenario: A newer frame before the rider lands
- **WHEN** a frame of generation 10 arrives while the call is under way and the answer carries riders with generation 9
- **THEN** the riders land, then one request asks for every set shown, the landed ones too, and the page lists generation 10

#### Scenario: A refresh of the page's own
- **WHEN** the page refreshes the resource after the call left and the answer then carries riders
- **THEN** the page shows the refresh's result, not the riders

#### Scenario: A rider clears Failed
- **WHEN** a set failed and the answer carries a rider for it
- **THEN** `Failed()` is false and the rider's value shows

#### Scenario: A set the page stopped showing
- **WHEN** a rider is for a set the page stopped showing while the call ran
- **THEN** it lands in the cache, and the next frame asks for the shown set only

#### Scenario: A malformed member
- **WHEN** an answer carries a `live` member that is malformed
- **THEN** the call fails, nothing lands and no request is made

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

### Requirement: A rider's live generation is read behind its resource's middleware
The generation of a live resource that rides a mutation's answer SHALL be read in
the request the resource's own middleware chain hands on, as the audience of the
page's live connection, before the reads run, not for the mutation's request: a
resource behind other middleware than the procedure or form would otherwise run
its audience function without what its chain hands on, and carry the generation
of another audience. A failing audience SHALL leave the reads of that resource out
of the answer, once logged.

#### Scenario: A resource behind other middleware
- **WHEN** a procedure rides the live resource `rows`, whose chain puts the account of the `X-Account` header in the context, the audience `rc1` has a generation of its own, and the call is made as `rc1`
- **THEN** the answer is `{"result":["t",""],"resources":[["t","rows of rc1"]],"live":[["uiRideAudienceTest.rows",G]]}` with G the generation of `rc1`, the one the connection's frames carry (`ui` `TestResourceRideLiveAudienceBehindItsChain`)

#### Scenario: An audience that fails
- **WHEN** the same call is made as a visitor whose audience function fails
- **THEN** the answer is `["t",""]` with the resource named in the resources header, and one error line naming the resource is logged (`ui` `TestResourceRideLiveAudienceBehindItsChain`)

### Requirement: A live resource of a released page gives its turn back
The document's live registry SHALL run at most four requests caused by frames at a
time. A live resource whose turn comes while its page is released (the shards
before it end theirs) SHALL ask nothing, settle nothing and give the turn back,
so the next page shown in the document in place has every turn free.

#### Scenario: Four instances and a resource
- **WHEN** a page has four live shard instances and a live resource waiting its turn behind them, the page is released, and the next page of the document, with four instances, opens its connection
- **THEN** all four ask again (eight shard requests in all) (`browser` `live.resourceRelease.test.mjs`: `a live resource whose turn comes while its page is released gives it back`)

### Requirement: A frame of generation 0 is no frame of the server
Generations start at 1; a page lists 0 for a name it holds no generation of, and
a live resource without one compares as 0. A resource frame of generation 0 SHALL
end the live connection as lost, asking nothing, and SHALL NOT pass for the
generation the page held.

#### Scenario: Generation 0
- **WHEN** a page with a live resource that lists generation 0 receives a frame of generation 0
- **THEN** the connection's state is `lost` and nothing is requested (`browser` `live.resource.test.mjs`: `a frame of generation 0 is refused, also for a resource without a generation`)

### Requirement: A mutation that carries the most sets counts its rides
A call whose page shows more sets of a resource than a mutation carries SHALL
still count the ride on each name, so a live frame during the call is held as with
fewer sets and the count ends at zero with the answer, and a later call of the page
holds a frame too.

#### Scenario: One set more than the limit
- **WHEN** a page shows one set more than `maxSets` of a live resource and a mutation rides it
- **THEN** a frame during the call is held (`browser` `live.resourceRelease.test.mjs`: `a frame during a mutation that carries the most sets is held too`)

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
