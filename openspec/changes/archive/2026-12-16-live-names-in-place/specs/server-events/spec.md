## MODIFIED Requirements

### Requirement: Delivery of server events
A server event SHALL be delivered at most once, only to pages connected
when it is emitted; it SHALL NOT be replayed after a hidden page is shown,
a reconnect, a restart or a full queue. The page SHALL dispatch it on its
window as a `CustomEvent` that does not bubble, its detail the text, as
the events of `cx.Emit`.

#### Scenario: Hidden page
- **WHEN** an event is emitted while a page that listens to it is hidden, and the page is shown
- **THEN** the page never receives that event

#### Scenario: Layout handler across a region swap
- **WHEN** a layout's handler listens to an event and a region swap changes the connection's other names
- **THEN** each emit of the event during and after the update arrives once, and the old region's handlers hear none
