## ADDED Requirements

### Requirement: Mount handler
`on.Mount(func() { ... })`, spread on an element, SHALL run its function
in the browser once for that element, shortly after the binding that first
binds it in the document, when that binding's element references exist. Its
function MAY set signals, call procedures, call element reference methods
and read a stream with `Each`. It SHALL NOT run on the server.

#### Scenario: Focus a new row
- **WHEN** a shard rendered again adds a row whose heading has `on.Mount(func() { heading.Focus() })`
- **THEN** the heading has focus once the render is shown

### Requirement: Mount handlers of kept, new and removed elements
A mount handler SHALL NOT run again for an element that a shard's render
keeps and binds anew. A new element SHALL run it: a row a render adds among
rows with unique keys, content replaced when the update in place fails, the
elements of a page reached in place. An element removed or released before
the run SHALL NOT run it; one kept whole with `Keep()` is never bound and
SHALL never run it.

#### Scenario: Later renders keep the row
- **WHEN** a row ran its mount handler, the visitor focuses another field and the shard renders again three times keeping the row
- **THEN** the handler does not run again and the field keeps focus

#### Scenario: Unlike a once-trigger
- **WHEN** a kept element carries `on.Visible(f, on.Once)` that ran and `on.Mount(g)` that ran, and its shard renders again
- **THEN** `f` may run again when the element is in view, and `g` does not

#### Scenario: Rows without keys
- **WHEN** a shard's rows have no key and a render adds a row at the top
- **THEN** the old first node shows the added row without running the handler, and the handler runs on the last row's new node

#### Scenario: Focus after a navigation in place
- **WHEN** a link leads in place to a page whose heading has `on.Mount(func() { heading.Focus() })`
- **THEN** the heading has focus once the page is shown, under either navigation driver
