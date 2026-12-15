## ADDED Requirements

### Requirement: Element found by its id
`ElementByID(id)` SHALL return an element reference that names the element
with that DOM id when one of its methods is called, so a handler or an
effect function SHALL be able to act on an element of another shard or
render. Every method of a ref that acts on its element SHALL work on it; on
the server they SHALL do nothing, and its `Attr()` SHALL panic, saying to
write `id="..."` on the element.

#### Scenario: Focus back to the opener of another shard
- **WHEN** a dialog in one shard has `on.Close(func() { show.Set(false); ElementByID("loadButton").Focus() })` and `<button id="loadButton">` is in another shard, and the dialog closes
- **THEN** the button has the focus

#### Scenario: Id not in the page
- **WHEN** a handler calls `ElementByID("missing").Focus()` and no element has that id
- **THEN** nothing happens and the focus stays where it was

#### Scenario: Attr on the server
- **WHEN** a render calls `ElementByID("loadButton").Attr()`
- **THEN** it panics with `rx.ElementByID: an element found by its id has no Attr; write id="..." on it`
