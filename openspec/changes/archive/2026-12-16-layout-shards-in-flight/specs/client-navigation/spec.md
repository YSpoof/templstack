## MODIFIED Requirements

### Requirement: A layout's shards catch up
On a region swap, a layout's shard instance whose content was replaced
since its frame was rendered, or whose request is under way, SHALL take the
destination's rendered content of that instance without a request, the
request under way cancelled, or, when the destination holds its placeholder
or the shard is live, ask again at once. An instance not replaced since
SHALL be left alone.

#### Scenario: Deferred menu after a sign-out
- **WHEN** a layout's deferred menu loaded signed in and a form in the page signs out and redirects within the frame
- **THEN** the menu asks again and shows the signed-out content

#### Scenario: Shard untouched
- **WHEN** a layout's shard was not replaced since its frame and the visitor navigates within the frame
- **THEN** nothing is requested and its nodes stay

#### Scenario: Request in flight, destination rendered
- **WHEN** a layout shard's request is under way and the destination holds the instance rendered
- **THEN** the destination's content is shown, the older answer never lands, and nothing more is requested

#### Scenario: Request in flight, destination's placeholder
- **WHEN** a deferred layout shard is still loading and the visitor navigates within the frame
- **THEN** the older request is aborted and exactly one new one is sent

#### Scenario: Request fails after a page swap
- **WHEN** the request a layout shard sends after a page swap fails
- **THEN** the destination's placeholder replaces the old content
