## MODIFIED Requirements

### Requirement: The first render sends nothing
A shard placed with `Component` SHALL send no request on its first render. A
shard placed with `Defer` SHALL send one, as "Deferred shards load when
bound" describes.

#### Scenario: Page load
- **WHEN** a page with a shard placed with `Component` loads
- **THEN** no shard request is sent until a signal changes

#### Scenario: Page load with a deferred shard
- **WHEN** a page with one shard placed with `Component` and one placed with `Defer` loads
- **THEN** exactly one shard request is sent, for the deferred one

## ADDED Requirements

### Requirement: Deferred placement
`@results.Defer(args..., fallback)` on `ui.Shard0` to `ui.Shard3` SHALL take
the shard's arguments, then a fallback component, which may be nil. In a
page render it SHALL write the shard's comments, marked as deferred, with
the fallback between them, and SHALL NOT call the shard's component. The
instance SHALL be numbered as `Component` numbers it.

#### Scenario: Slow component not run
- **WHEN** a page places `@report.Defer(Spinner())` and the page renders
- **THEN** the HTML holds the spinner between the deferred shard's comments and the report's component did not run

#### Scenario: No fallback
- **WHEN** a page places `@report.Defer(nil)`
- **THEN** nothing stands between the shard's comments

#### Scenario: Same instance as Component
- **WHEN** a page places `@a.Component()` and then `@b.Defer(nil)`
- **THEN** the deferred shard's instance is `2`

### Requirement: The fallback belongs to the enclosing scope
The fallback SHALL render outside the shard's scope, so a signal it creates
gets an identity of the enclosing scope and is never sent as state of the
shard. Its bindings SHALL be released when the content arrives.

#### Scenario: State in the fallback
- **WHEN** a fallback creates `State(ctx, 0)` for a deferred shard of instance `1` placed in the page
- **THEN** the signal's identity is a number, and the load's request sends no signal entries

### Requirement: Deferred shards load when bound
When a page with deferred shards is bound, after a load or a navigation in
place, the browser SHALL send each deferred shard's request, the request of a
render again with the current arguments, and SHALL show the answer in place
of the fallback, as a render again does. A signal change before the answer
SHALL supersede the load as it supersedes any request.

#### Scenario: Content replaces the fallback
- **WHEN** a page with `@results.Defer(query, Skeleton())` is bound and the answer arrives
- **THEN** the shard shows the results, the skeleton is gone, and the results' bindings work

#### Scenario: Navigation in place
- **WHEN** a visitor navigates in place to a page with a deferred shard
- **THEN** the shard is requested once that page is bound

#### Scenario: Change during the load
- **WHEN** the visitor changes `query` before the load's answer arrives
- **THEN** the load's answer is ignored and the shard shows the render for the new value

### Requirement: One request per deferred shard
Each deferred shard SHALL send its own request, in document order, after the
page is bound; several deferred shards SHALL NOT be combined into one
request.

#### Scenario: Three deferred shards
- **WHEN** a page has three deferred shards
- **THEN** three shard requests are sent, in the order of the shards in the document

### Requirement: Defer inside a render again
Inside a shard's render again, including a deferred shard's load, `Defer`
SHALL render like `Component`: the ordinary comments and the component's
content, without the fallback. The fallback SHALL still be rendered there,
into nothing, so that signals and shards after it get the identities and
instance numbers they have on the page.

#### Scenario: Nested deferred shard
- **WHEN** a shard whose content places `@detail.Defer(id, Spinner())` renders again
- **THEN** the answer holds the detail's content between ordinary shard comments and no spinner

#### Scenario: Signal after a deferred shard
- **WHEN** shard P places `@child.Defer(F)` with a `State` in F, then creates `y := State(ctx, "")`, and the visitor changed y before P renders again
- **THEN** y has the identity `1:1` in both renders and keeps the visitor's value

### Requirement: A deferred load that fails
When a deferred shard's load fails, the fallback SHALL stay, the failure
SHALL be reported in the console as for any shard request, and the shard's
failure state SHALL be set where `add-pending-state` defines one. No request
SHALL be sent again until a signal argument changes or the shard is
refreshed.

#### Scenario: Server error
- **WHEN** a deferred shard's load answers 500
- **THEN** the fallback stays, the console reports the failure, and no further request is sent until a signal argument changes

### Requirement: Deferred shards without JavaScript
Without JavaScript, the fallback SHALL be what the page shows in the
deferred shard's place.

#### Scenario: Scripts off
- **WHEN** a page with `@report.Defer(Note())` is loaded with scripting off
- **THEN** the note is shown and no shard request is sent
