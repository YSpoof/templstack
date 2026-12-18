## ADDED Requirements

### Requirement: A page's view calls components of its package
A page's view SHALL call a component of any file of the page's package and
be built as if the component were in the page's file, the component's blocks
written by reference into the table of its own file. A page that calls, from
another file, a component the browser cannot render SHALL have no view, its
table SHALL have no member `v`, and the server SHALL render it.

#### Scenario: A component with state, a handler and a block
- **WHEN** a page calls `otherPanel` of another file twice, a component with state, a handler and a block of its own
- **THEN** the page has a view, and the browser's render equals the server's

#### Scenario: A component that reads ctx
- **WHEN** a page calls `otherGreeting` of another file, which reads `viewer(ctx)`
- **THEN** the page has no view, its table has no member `v` and the server renders it

#### Scenario: A page that calls a component of another file
- **WHEN** the generator runs over a package whose page `OtherFile` calls `Home` of another file
- **THEN** the page has a view, and the pinned views and their diff goldens hold it
