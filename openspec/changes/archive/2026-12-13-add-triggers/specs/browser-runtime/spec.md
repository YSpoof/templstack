# Spec Delta

## ADDED Requirements

### Requirement: Visible trigger
A `visible` trigger SHALL run its handler each time its element goes from
not intersecting the viewport to intersecting it, by any pixel, an element
in view when bound included; with `once` it SHALL stop after the first run.

#### Scenario: Scrolled into view
- **WHEN** an element with a `visible` trigger below the fold is scrolled into view, out, and in again
- **THEN** the handler runs twice, or once with `once`

### Requirement: Size trigger
A `size` trigger SHALL run its handler with the element's `offsetWidth` and
`offsetHeight` when it is bound and whenever the pair changes, with
`debounce` and `throttle` applied as for handlers.

#### Scenario: First size and a change
- **WHEN** an element of 200 by 50 pixels with a `size` trigger is bound and later becomes 300 pixels wide
- **THEN** the handler runs with 200, 50 and then with 300, 50

### Requirement: Interval trigger
An `interval` trigger SHALL run its handler every `every` milliseconds,
counted from the end of the previous run, never while a previous run awaits,
and never while the document is hidden; when the document shows again a
run whose time has passed SHALL happen at once.

#### Scenario: Hidden document
- **WHEN** a page with a 1-second interval is hidden for 5 seconds and shown again
- **THEN** the handler does not run while hidden and runs once when shown

#### Scenario: Slow handler
- **WHEN** an interval's handler awaits a procedure that takes longer than the interval
- **THEN** the next run starts only after it settled

### Requirement: Triggers belong to the element's part
Each trigger SHALL stop (observer disconnected, timer cleared, listeners
removed) when the element's part of the page is released. A trigger marker
SHALL carry the page's token, and one with an unknown name or malformed
options SHALL bind nothing and be reported. The kind `t` SHALL be in the
shared table of marker kinds.

#### Scenario: Navigation in place
- **WHEN** a page with an interval is left by navigation in place
- **THEN** the handler never runs again

#### Scenario: Kept element of a shard rendered again
- **WHEN** a shard is rendered again and its morph keeps an element with a `visible/once` trigger that already ran, and one with a `size` trigger
- **THEN** both are bound anew from the new content: `visible` runs again when the element enters the viewport, and `size` reports the size again
