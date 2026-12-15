## ADDED Requirements

### Requirement: ElementByID checks at generation
The generator SHALL accept `ElementByID(id)` only with a constant string id
of at least one character and no space, only as the receiver of a method
call written at once, `ElementByID("loadButton").Focus()`, and only in a
handler or an effect function, a shared handler function included. The id is
template text compiled into the page's JavaScript, never a visitor's value.
Each other use SHALL fail generation with its message.

#### Scenario: Id from a variable
- **WHEN** a handler calls `ElementByID(name).Focus()` with `name` a variable
- **THEN** generation fails with "the id of rx.ElementByID must be a constant string, as rx.ElementByID("loadButton")"

#### Scenario: Empty id or an id with a space
- **WHEN** a handler calls `ElementByID("").Focus()` or `ElementByID("load button").Focus()`
- **THEN** generation fails with `rx.ElementByID(""): an id has at least one character and no spaces`, the id quoted as written

#### Scenario: Result kept in a variable
- **WHEN** a handler writes `b := ElementByID("loadButton"); b.Focus()`
- **THEN** generation fails with "using rx.ElementByID except to call a method of its result, as rx.ElementByID("loadButton").Focus()"

#### Scenario: Outside a handler
- **WHEN** a template's Go code or a reactive value calls `ElementByID("loadButton").Focus()`
- **THEN** generation fails with "acting on an element outside a handler"

#### Scenario: Attr
- **WHEN** a template spreads `ElementByID("loadButton").Attr()`
- **THEN** generation fails with `an element found by its id has no Attr; write id="loadButton" on the element`
