## ADDED Requirements

### Requirement: Mount trigger
A trigger marker named `mount`, which takes no option, SHALL run its handler
in a microtask after the binding pass that bound it, only when its part of
the page lives and its element is in the document then. The runtime SHALL
remember per element each mount reference that ran and SHALL NOT run it
again for that element. A `mount` marker with an option SHALL bind nothing
and be reported, on the server and in the runtime alike.

#### Scenario: Kept and new rows
- **WHEN** a shard whose row `a` ran its mount handler renders again with rows `a` and `b`, and the morph keeps `a`
- **THEN** the handler runs for `b` only

#### Scenario: Two mount handlers on one element
- **WHEN** an element carries two mount markers and its shard renders again keeping it
- **THEN** each handler ran once on the first binding, and none runs after the render

#### Scenario: Gone before the run
- **WHEN** an element with a mount marker is removed, or its part released, in the task that bound it
- **THEN** the handler does not run

#### Scenario: Replaced content
- **WHEN** a shard's update in place fails and its content is replaced by the answer
- **THEN** each mount handler of the replaced content runs, its elements being new

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t mount/once`
- **THEN** nothing is bound and the console names the reference
