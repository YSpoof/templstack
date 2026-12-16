## MODIFIED Requirements

### Requirement: What a region swap keeps
On a region swap the layouts' nodes, owners, signals, handlers, refs,
timers, intervals, streams, live shards, open dialogs and popovers, media,
scroll positions and focus SHALL stay, and `on.Mount` of their elements
SHALL NOT run again.

#### Scenario: Layout mount
- **WHEN** a layout element has `on.Mount` and the visitor navigates within the frame
- **THEN** the mount handler ran once, at the first load

#### Scenario: Layout stream across other live names
- **WHEN** a layout reads a restarting stream and the two pages' regions listen to different server events
- **THEN** the stream keeps its run, no live connection or attach is made, and the state stays `open`
