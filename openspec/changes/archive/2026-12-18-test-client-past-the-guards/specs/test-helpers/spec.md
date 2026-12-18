## ADDED Requirements

### Requirement: A client past the guards
`c.PastGuards(stand)` SHALL return a copy of `c` whose requests run behind
`stand`, a `func(http.Handler) http.Handler` the test writes, wherever they
would run behind a directory's middleware chain (a page, a navigation, a page
data request, a resource, a procedure, a stream, a form, a shard, a direct
upload's hook, and a route's chain), instead of that chain. The stand-in SHALL
be constructed for the request and SHALL count as the chain having run: a page
past the guards places the shards and reads the resources of its directory,
and the placement check SHALL see the real chain. What a declaration behind no
middleware serves SHALL run as before. The origin and token checks, the
decoding and bounds of arguments, the rule of reads that write and the
request's shape SHALL stay real, and a request refused by the origin check
SHALL never reach the stand-in. The stand-in SHALL travel in the request's
context under a key internal to the module, so no header, cookie, query or
body of a request from the network SHALL turn it on. The copy SHALL share the
cookies of `c`; `c`, and a client `With` or `From` makes of `c` before or
after, SHALL stay behind the real chains, while a client `With` or `From` makes
of the copy SHALL be past the guards too. A nil `stand` SHALL fail the test,
naming `uitest.PastGuards`.

#### Scenario: The function's own check answers
- **WHEN** a resource, a procedure, a form, a shard, a page data read, a page and a navigation, each behind a guard that answers 401 without a visitor, are reached anonymously, as a visitor the guard refuses, past the guards as a viewer who is not the owner, and past the guards as the owner
- **THEN** the first two answer 401 and the third 404 from the function's own check; the owner's answers 200 (a form's stay 204), with the owner's note, call result, page data value and shard markup (`ui/uitest` `TestPastGuards`)

#### Scenario: A page past the guards places its shard
- **WHEN** the page `/` of the directory is got past the guards as the owner
- **THEN** it answers 200 with the owner's card, and the card's shard is found on it and refreshed past the guards (`ui/uitest` `TestPastGuards`)

#### Scenario: The origin check stays
- **WHEN** a copy that counts how often the stand-in is built is made `From` another site and calls a procedure, reads a resource and submits a form
- **THEN** each answers 403 and the stand-in was never built (`ui/uitest` `TestPastGuardsKeepsTheOriginCheck`)

#### Scenario: A copy changes nothing else
- **WHEN** the original, its `With` and its `From` read the guarded resource, and so do the copy, its `With` and its `From`
- **THEN** the first three answer 401 from the guard and the other three 200 (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: A nil stand-in
- **WHEN** a test passes `nil` to `PastGuards`
- **THEN** the test fails, naming `uitest.PastGuards` and `nil` (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: Nothing from the network turns it on
- **WHEN** a plain client sends, with every request, headers named like a stand-in or a viewer, an `Authorization` header, cookies `viewer` and `stand-in`, and a query naming the owner
- **THEN** a resource, a call and a page answer 401 from the guard (`ui/uitest` `TestPastGuardsNotFromTheNetwork`)

### Requirement: The resources are listed through a recovering middleware
`Client.Resources()` and `ResourceByName` SHALL find the route tree through
the tree's probe request, which the tree's handler ends at once, so that a
panic SHALL NOT reach a middleware an application wraps around the handler.

#### Scenario: A recovery middleware around the handler
- **WHEN** a client of a handler wrapped in a recovering middleware lists the resources and, past the guards, reads one by name
- **THEN** the list is the tree's one resource, the read gives its value, and the middleware recovered nothing (`ui/uitest` `TestResourcesThroughRecovery`)
