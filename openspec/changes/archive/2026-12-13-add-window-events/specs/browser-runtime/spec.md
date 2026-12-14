# Spec Delta

## ADDED Requirements

### Requirement: Handlers on the window and the document
A handler marker of the window kind SHALL add its listener to the window of
the element's document, and one of the document kind to that document. The
marker SHALL stay an attribute on the element and SHALL carry the page's
token like every marker.

#### Scenario: Key on the window
- **WHEN** an element carries a window handler for `keydown` and a `keydown` fires on the window
- **THEN** the handler runs with the event's key

#### Scenario: Forged window marker
- **WHEN** user HTML holds a window handler marker without the page's token
- **THEN** no listener is added to the window

### Requirement: Window and document listeners belong to the element's part
A window or document listener SHALL be removed when the part of the page its
element belongs to is released (navigation in place, a shard rendered
again, disposal of the page) and added again when new content binds the
marker again. A listener removed during a dispatch SHALL NOT call its
handler.

#### Scenario: Navigation in place
- **WHEN** a page with a window `keydown` handler is left by navigation in place for a page without one
- **THEN** the window has no listener of the old page left, and a `keydown` runs no handler of the old page

#### Scenario: Shard rendered again
- **WHEN** a shard whose content carries a window handler is rendered again three times
- **THEN** the window has exactly one listener for it, that of the current content

### Requirement: Marker kinds are shared
The kinds of the attribute markers (`b` attribute, `c` class, `y` style,
`e` element handler, `w` window handler, `d` document handler) SHALL be the
same for the server and the runtime, pinned by one table both sides test
against. The runtime SHALL skip and report a marker of any other kind.

#### Scenario: Unknown kind
- **WHEN** a marker with the page's token has the kind `x`
- **THEN** nothing is bound for it and the console names the reference
