## MODIFIED Requirements

### Requirement: Observing a live connection
`Client.Live(page, resources...)` SHALL open the live connection the answer `page` would hold while shown, listing each live shard it places with its marker's generation, each server event a handler of it listens to, and the live resources given as `Listening(res)` or `ListeningAt(res, gen)`, with the client's cookies; `Shards()`, `Resources()` and `Events()` SHALL return what the open frame kept and `Next()` the next frame other than a ping, waiting for it. The connection SHALL end with the test or `Close()`.

#### Scenario: The wake alone brings the rows
- **WHEN** a test opens `Client.Live` for a page with live shard `tool.cards` and calls `ui.Invalidate(cards)`
- **THEN** `Next()` returns a refresh frame naming `tool.cards`

#### Scenario: Event for the page
- **WHEN** a test opens `Client.Live` for a page whose handler listens to `player:toast` and calls `ui.Emit(toast, "Saved")`
- **THEN** `Events()` lists `player:toast` and `Next()` returns the event with detail `Saved`

## ADDED Requirements

### Requirement: Listening to live resources in a test
`Listening(res)` SHALL list the live resource declared as `res` with the generation the page's table carries for it, and `ListeningAt(res, gen)` with the generation stated (`0`, or an old one, to be told at once). `Live.Resources()` SHALL return the names of the resources the connection kept, a resource the visitor's middleware refuses left out, an empty non-nil list when all are refused and nil when none was listed. `ui.Invalidate(res)` and `ui.InvalidateFor(res, audience)` SHALL reach it as a frame of kind `resource` with `Name` and no data, an invalidation of another audience not at all; a resource listed with a generation other than the current one SHALL be answered with one such frame at once, and one listed with the current one with none.

#### Scenario: Kept and invalidated
- **WHEN** a test lists `Listening(Visits)` and `Listening(Mine)` for the page `/live`, a visitor with the cookie `acct` of `ann`, then calls `ui.Invalidate(Visits)`, `ui.InvalidateFor(Mine, "bob")` and `ui.InvalidateFor(Mine, "ann")`
- **THEN** `Resources()` is `fixture.mine`, `fixture.visits`; no frame waits at connect; the frames are `resource` `fixture.visits` and `resource` `fixture.mine`, and no more

#### Scenario: A stale generation
- **WHEN** the page's table is read, `ui.Invalidate(Visits)` is called, and a connection lists `Listening(Visits)`
- **THEN** one `resource` frame for `fixture.visits` follows the open frame, and no more

#### Scenario: A current generation
- **WHEN** a connection lists `Listening(Visits)` for a page loaded after the last invalidation
- **THEN** no frame waits

#### Scenario: Generation zero
- **WHEN** a connection lists `ListeningAt(Visits, 0)` for the page
- **THEN** one `resource` frame for `fixture.visits` follows

#### Scenario: A refused resource
- **WHEN** a connection lists `ListeningAt(guarded.Tally, 0)` as a visitor the middleware refuses, and then as a member (cookie `member` of `1`)
- **THEN** the first `Resources()` is an empty list and no frame waits; the member's is `guarded.tally` and a `resource` frame follows

#### Scenario: No resource listed
- **WHEN** a connection lists no resource
- **THEN** `Resources()` is nil

### Requirement: Listing refused
`Client.Live` SHALL fail the test, naming `uitest.Live`, for: `Listening(res)` of a resource the page's table carries no generation for (a page shows a live resource only where a reactive read follows it), the message naming the resource and `ListeningAt`; a resource listed twice; a value that is no resource; and an empty `LiveResource`.

#### Scenario: A page that does not show it
- **WHEN** `Live(home, Listening(Visits))` is called for a page that shows none
- **THEN** the test fails with `uitest.Live`, `fixture.visits` and `ListeningAt`

#### Scenario: Twice
- **WHEN** `Live(page, ListeningAt(Visits, 1), Listening(Visits))` is called
- **THEN** the test fails with `uitest.Live` and `twice`

#### Scenario: Not a resource
- **WHEN** `Live(page, Listening(List))` is called with a shard
- **THEN** the test fails with `uitest.Live` and `no resource`

#### Scenario: Empty
- **WHEN** `Live(page, LiveResource{})` is called
- **THEN** the test fails with `uitest.Live` and `empty`

### Requirement: Sending the sets a page shows
`c.ShowingResources(uitest.Shown(res, args...)...)` SHALL return a client that is the same visitor and sends, with its next calls and submissions in place, the argument sets a page shows of the resources a procedure or form declares with `ui.Refreshes`, as the runtime does, and shows the `Showing` placements too; other clients SHALL send none. It SHALL fail the test, before any request is sent, for: a set of a resource the procedure or form does not declare (naming the resource and `ui.Refreshes`), arguments that do not fit the resource's parameters, a set twice, a value that is no resource, more than 32 sets, an empty set (`ResourceSet{}`), and a submission without `InPlace()`.

#### Scenario: Placements and sets together
- **WHEN** a client with `Showing(list)` and `ShowingResources(Shown(Posts, 1), Shown(Visits))` calls a procedure that refreshes `visits`
- **THEN** both ride in one request, and a client without `ShowingResources` that makes the same call sends none

#### Scenario: A resource the procedure does not declare
- **WHEN** `ShowingResources(Shown(Posts, 1)).Call(Add, "x")` is called, `Add` declaring no `Refreshes`, or `Call(Greet, "x")`
- **THEN** the test fails with `uitest.Call` and `fixture.posts`, the first also with `ui.Refreshes`

#### Scenario: Arguments that do not fit
- **WHEN** a set is `Shown(Posts, "one")` or `Shown(Posts)` for a resource that takes an `int`
- **THEN** the test fails with `uitest.Call` and `argument 1` or `argument`

#### Scenario: A set twice and a non-resource
- **WHEN** `Shown(Posts, 1)` is given twice, or `Shown(List)` of a shard
- **THEN** the test fails with `uitest.Call` and `twice`, or `no resource`

#### Scenario: Too many sets
- **WHEN** 33 sets are given
- **THEN** the test fails naming `33` and `32`

#### Scenario: An empty set
- **WHEN** `ShowingResources(ResourceSet{})` is called
- **THEN** the test fails with `uitest.ShowingResources` and `empty`

#### Scenario: A submission
- **WHEN** a submission is sent without `InPlace()`, or in place for a form that does not declare the resource
- **THEN** the test fails with `uitest.Submit` and `InPlace`, or `fixture.posts`

#### Scenario: Nothing is sent for a refusal
- **WHEN** any of these calls is refused
- **THEN** the handler received no request for it

### Requirement: Reading what rode
`answer.Carried(res, args...)` SHALL return the item the answer carries for the set, as the answer of the resource's own request (as `Client.Resource` returns it): `Value` reads its result as the caller's type, `Status` is 200 or the status the resource chose (`cx.Fail`), and `Value` fails the test for a status that is not 2xx and for a type other than the result's. It SHALL return nil when nothing rides for the set: the function did not refresh the resource, failed, redirected or refreshed the page. It SHALL fail the test for a set the request did not carry (naming the resource and `ShowingResources`), for arguments that do not fit (`argument`), and for a value that is no resource (`no resource`).

#### Scenario: Two sets ride
- **WHEN** a client shows `Posts` for pages 2 and 1 and calls a procedure that returns `posts` and refreshes it
- **THEN** `Value[string]` is `posts`, `answer.Refreshes(Posts)` is true, each page's `Carried` has status 200 and the rows of that page, and equals `c.Resource(Posts, 2)`'s value

#### Scenario: A type other than the result's
- **WHEN** `Value[[]string]` reads a carried item whose result is rows
- **THEN** the test fails with `uitest.Value`

#### Scenario: Not refreshed
- **WHEN** the procedure refreshes `visits` and the client shows `Posts` and `Visits`
- **THEN** `Carried(Posts, 1)` is nil, `Carried(Visits)` has `c.Resource(Visits)`'s value, and the shard of `Showing` that was not refreshed renders nothing

#### Scenario: Nothing refreshed
- **WHEN** the procedure answers `none` and refreshes nothing
- **THEN** its value is `none` and `Carried` is nil

#### Scenario: The resource's status
- **WHEN** the client shows `Posts` for pages 0 and 1, and page 0 is a 404
- **THEN** `Carried(Posts, 0).Status` is 404, `Value` of it fails the test with `uitest.Value` and `404`, and page 1 rides beside it

#### Scenario: Failure, redirect and a page refresh
- **WHEN** the procedure fails with 409, redirects to `/signin` or refreshes the page
- **THEN** `Carried` is nil, the status is 409, `Redirect()` is `/signin`, or `RefreshesPage()` is true

#### Scenario: A submission in place
- **WHEN** a client shows `Posts` for page 3 and submits a form declared with `ui.Refreshes(Posts)` with `InPlace()`
- **THEN** the answer stayed and `Carried(Posts, 3)` has the rows of page 3

#### Scenario: A set the request did not carry
- **WHEN** `Carried(Posts, 2)`, `Carried(Posts)` or `Carried(List, 1)` is called for a request that carried only `Posts` page 1
- **THEN** the test fails with `uitest.Carried` and respectively `fixture.posts` and `ShowingResources`, `argument`, `no resource`
