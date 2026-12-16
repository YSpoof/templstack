## ADDED Requirements

### Requirement: Live state stays out of the frame
In the frame of a page that names its visitor, a signal made with
`LiveState` SHALL count by identity and type, and each span the browser
renders from it SHALL count by its marker alone.

#### Scenario: Only the live value differs
- **WHEN** two renders differ only in a layout live state's value, shown as text, attribute, class toggle, style value, binding, block body or rewritten derived value
- **THEN** their frame digests are equal

#### Scenario: Another capture differs
- **WHEN** another value the same expression or block captures differs
- **THEN** the frame digests differ

#### Scenario: Read where the browser does not follow it
- **WHEN** the live value is rendered as plain text, a shard's argument or a derived value not rewritten
- **THEN** the frame digests differ

#### Scenario: Kept value
- **WHEN** a page swap keeps a layout whose live state the destination starts from another value
- **THEN** the signal keeps the browser's value and its bindings do not run

### Requirement: Values leave the frame for a named visitor
The frame digest SHALL leave out live shards' content and live state's
values only for a page that names its visitor.

#### Scenario: No visitor named
- **WHEN** two pages that name no visitor differ in a layout live shard's content or live state's value
- **THEN** their frame digests differ

#### Scenario: Deferred live shard of no named visitor
- **WHEN** a page swap to a page of no named visitor keeps a loaded deferred live shard
- **THEN** it asks again

### Requirement: Development names the differing part
In development mode the page SHALL announce its frame's parts, and a body
swap for another frame of the same visitor SHALL name the first part that
differs on the console.

#### Scenario: Differing frame
- **WHEN** a navigation in development mode replaces the body for a frame that differs at a text marker
- **THEN** the console names that marker

#### Scenario: Production
- **WHEN** a page renders in production
- **THEN** it announces no frame parts

## MODIFIED Requirements

### Requirement: A layout's live shards stay out of the frame
For a page that names its visitor, the frame digest SHALL take a live shard
outside the page region by its start comment without its `live=GEN` word
and its end comment; its content and the state only its content captures
SHALL NOT count.

#### Scenario: Invalidated between two renders
- **WHEN** two renders of a page differ only in a layout live shard's generation, content and inner state
- **THEN** their frame digests are equal

#### Scenario: Other arguments
- **WHEN** a layout live shard's arguments differ, or a layout state passed to it starts from another value
- **THEN** the frame digests differ

#### Scenario: A shard of no live
- **WHEN** a layout shard that is not live renders other content
- **THEN** the frame digests differ
