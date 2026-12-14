## ADDED Requirements

### Requirement: View transitions around a shard morph
A shard's new content SHALL be put in place inside a view transition of type
`shard` when an element around the shard, the `html` element excluded,
carries `data-templstack-transition` with any value but `off`, and `off` is
not on it or an ancestor; the cases of "When no view transition starts" of
`client-navigation` SHALL apply. An answer that is superseded, or whose
shard was released before the update ran, SHALL change nothing.

#### Scenario: Results that fade
- **WHEN** a shard sits inside `<section data-templstack-transition>` and renders again
- **THEN** the morph runs inside a view transition of type `shard`

#### Scenario: No frame rendered
- **WHEN** the browser does not call a shard transition's update within 500 ms
- **THEN** the new content goes in without a transition, as for a navigation ("A transition the browser does not start in time is abandoned" of `client-navigation`)

#### Scenario: Page-wide setting only
- **WHEN** only the `html` element carries the attribute and a shard renders again
- **THEN** no view transition is started for the morph

### Requirement: Focus inside a shard transition
Focus and the selection of a focused element in the shard SHALL be restored
inside the transition's update, so the visitor's typing is not interrupted.

#### Scenario: Typing in a search shard
- **WHEN** a visitor types in an input inside a shard that opted in and the shard renders again
- **THEN** the input keeps focus and its caret position

### Requirement: Which shard updates are animated
Every update of a shard that opted in SHALL be a candidate, the first load of
a deferred or lazy part included. An answer whose content, the render's token
aside, equals the content the shard last received SHALL be put in place
without a view transition. An optimistic guess SHALL never start one.

#### Scenario: Unchanged poll
- **WHEN** a polled shard that opted in receives the same rows it shows
- **THEN** no view transition is started

#### Scenario: Deferred part arrives
- **WHEN** a deferred shard inside `<section data-templstack-transition>` loads
- **THEN** the fallback turns into the content inside a view transition of type `shard`

### Requirement: Kept elements in a transition
A whole kept element that takes part in an animated update and has no
`view-transition-name` of its own SHALL get a temporary name `templstack-keep-N`,
unique in the document, before the transition starts, removed when the
transition finished or was skipped.

#### Scenario: Playing video in a shard
- **WHEN** a shard that opted in holds `<video id="intro" { Keep()... }>` and renders again
- **THEN** the video has a `view-transition-name` during the transition and none after it
