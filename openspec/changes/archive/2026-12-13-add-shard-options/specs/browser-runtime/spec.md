## ADDED Requirements

### Requirement: Option words of a shard marker
The start comment of a shard with options SHALL carry them as words after
the placement word: `debounce=MS` and `every=MS`, in that order, MS the
delay in whole milliseconds; a lazy placement SHALL carry `lazy`. A number
outside the limits of the shared table, a word that takes a number without
one, or a word given twice SHALL make the marker malformed: no shard is
bound and no request is sent.

#### Scenario: Marker of a debounced shard
- **WHEN** a shard registered with `ui.Debounce(300*time.Millisecond)` is placed with `Component` as instance 1
- **THEN** its start comment reads `ts# TOKEN hello.results 1 debounce=300 PAYLOAD`

#### Scenario: Out of range
- **WHEN** a start comment with the page's token carries `every=10`
- **THEN** the console reports the shard as skipped and no timer is started

### Requirement: Bounded timers per shard instance
The runtime SHALL keep, per shard instance, at most one debounce timer, one
poll timer, one `visibilitychange` listener and one `IntersectionObserver`,
and SHALL release each when the instance's owner is released.

#### Scenario: Instance replaced
- **WHEN** a polled shard's parent renders again and places a new instance
- **THEN** only the new instance's timer remains
