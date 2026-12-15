## ADDED Requirements

### Requirement: Element looked up by its id at each call
A method of an element found by its id SHALL look the element up with the
page document's `getElementById` each time it is called, and SHALL call the
same DOM method with the same constant arguments as a ref's. With no element
of that id it SHALL do nothing; development mode SHALL log it once per id
and method.

#### Scenario: Two elements with one id
- **WHEN** two elements have the id `loadButton` and a handler calls `focus` on it by id
- **THEN** the first in document order has the focus

#### Scenario: Element of another shard
- **WHEN** a handler calls `$.byID("loadButton").focus()` and the button with that id is in another shard
- **THEN** the button has the focus

#### Scenario: Shard rendered again
- **WHEN** the shard holding `id="loadButton"` is rendered again and a handler then calls `focus` on it by id
- **THEN** the element of the new content has the focus

#### Scenario: Absent id in development mode
- **WHEN** a development page calls `focus` twice for an id no element has
- **THEN** nothing happens and the console shows one error naming the id
