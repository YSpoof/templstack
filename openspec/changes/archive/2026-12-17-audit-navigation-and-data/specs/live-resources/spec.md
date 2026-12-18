## ADDED Requirements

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
