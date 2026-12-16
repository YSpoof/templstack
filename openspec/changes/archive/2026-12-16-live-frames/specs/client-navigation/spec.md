## ADDED Requirements

### Requirement: A layout's live shards stay out of the frame
The frame digest SHALL take a live shard outside the page region by its
start comment without its `live=GEN` word and its end comment; its content
and the state only its content captures SHALL NOT count.

#### Scenario: Invalidated between two renders
- **WHEN** two renders of a page differ only in a layout live shard's generation, content and inner state
- **THEN** their frame digests are equal

#### Scenario: Other arguments
- **WHEN** a layout live shard's arguments differ, or a layout state passed to it starts from another value
- **THEN** the frame digests differ

#### Scenario: A shard of no live
- **WHEN** a layout shard that is not live renders other content
- **THEN** the frame digests differ

### Requirement: The region's scroll containers
The elements around the page region, up to the `body`, whose computed
`overflow-y` or `overflow-x` is `auto`, `scroll` or `overlay` SHALL scroll
on a region swap as the window does: to the top forward, back to their
position on back and forward, kept with `data-templstack-noscroll` and on a
refresh.

#### Scenario: Forward
- **WHEN** the layout's `<main>` with `overflow-y: auto` around the region is scrolled to 300 and a link swaps the region
- **THEN** it is at 0, and a list beside the region keeps its position

#### Scenario: Back
- **WHEN** the visitor goes back to the entry left with `<main>` at 300
- **THEN** it is at 300

#### Scenario: Kept position
- **WHEN** the link carries `data-templstack-noscroll`
- **THEN** `<main>` stays where it was

#### Scenario: Fragment
- **WHEN** the link names a fragment in the destination
- **THEN** its target is scrolled into view inside `<main>`

## MODIFIED Requirements

### Requirement: A layout's shards catch up
On a region swap, a layout's shard instance whose content was replaced
since its frame was rendered, or whose request is under way, SHALL take the
destination's rendered content of that instance without a request, the
request under way cancelled, or, when the destination holds its
placeholder, ask again at once. A live instance SHALL ask again only when
the destination names another generation or its last request failed. An
instance not replaced since SHALL be left alone.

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

#### Scenario: Live shard refreshed by a frame
- **WHEN** a layout live shard took a refresh frame's generation and content, and the destination names that generation
- **THEN** nothing is requested

#### Scenario: Live shard that missed a frame
- **WHEN** the destination names another generation than the one a layout live shard holds
- **THEN** it asks once, in place, and holds the destination's generation

#### Scenario: Live shard with other arguments
- **WHEN** the destination holds a layout live shard's instance with other arguments
- **THEN** the body is replaced

### Requirement: What a region swap keeps
On a region swap the layouts' nodes, owners, signals, handlers, refs,
timers, intervals, streams, live shards, open dialogs and popovers, media,
scroll positions beside the region and focus SHALL stay, and `on.Mount` of
their elements SHALL NOT run again.

#### Scenario: Layout mount
- **WHEN** a layout element has `on.Mount` and the visitor navigates within the frame
- **THEN** the mount handler ran once, at the first load
