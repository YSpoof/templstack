## ADDED Requirements

### Requirement: Streams are handles in a view
A page's view SHALL hold a stream (`ui.NewStream0` to `ui.NewStream3`) as it
holds a resource or a procedure: a handle, read whole, whose calls, `Each`,
`Pending` and `Failed`, a handler or a marker makes in the browser; a stream
SHALL not stop the page. A stream or a resource handle passed to a component
of another package SHALL build.

#### Scenario: A page with a stream
- **WHEN** a page's handler calls `Ticks.Each(3, ...)` and its markup reads `Ticks.Pending()` and `Ticks.Failed()`
- **THEN** the page has a view, and the view's region, identities and reads equal the server's

#### Scenario: Handles passed to another package
- **WHEN** blocks pass a stream handle and a resource handle as arguments to components of another package
- **THEN** both blocks build with no warning

### Requirement: Components, children and values in a view
A page's view SHALL call components with children, make and render component
values, declare `Ref` and `Derived`, spread attributes and call generic
components as a block does, with the page's own rules for state and reads.

#### Scenario: A page with all of it
- **WHEN** the case pages `/children`, `/refs` and `/spreads` render on the server and their views in the browser
- **THEN** each page region, with the state identities and the reads, equals the server's
