## MODIFIED Requirements

### Requirement: Event for content that appeared or changed
The runtime SHALL dispatch `templstack:content` on the page's `document` when content appeared or changed on the page, with detail `{ cause, elements }`, `elements` a list of its own, in document order, holding only elements still in the page and none inside another listed element, so that a script's `setUp(root)` over each visits every element once. It SHALL fire right after the specific event of the same moment and SHALL NOT bubble nor be cancelable. `cause` SHALL be `ready` (`elements`: the body, after `templstack:ready`), `navigate` (after `templstack:navigate`: the page region's top-level elements for a swap of the page region, the body for a swap of the body, and no event when nothing was swapped), `shard` (after `templstack:shard`, with that event's elements) or `block`. The existing events SHALL be dispatched as before.

#### Scenario: Ready
- **WHEN** the runtime has bound the page and dispatched `templstack:ready`
- **THEN** `templstack:content` of cause `ready` follows with the body alone, not bubbling and not cancelable

#### Scenario: Shard
- **WHEN** the answer of a shard replaced its markup and `templstack:shard` was dispatched
- **THEN** `templstack:content` of cause `shard` follows with the same elements, in a list of its own

#### Scenario: Navigation swapping the page region
- **WHEN** a navigation in place replaced the page region
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the region's top-level elements

#### Scenario: Navigation swapping the body
- **WHEN** a navigation in place replaced the body
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the body

#### Scenario: A view the browser rendered
- **WHEN** a navigation in place is rendered in the browser by the page's view
- **THEN** `templstack:navigate` and one `templstack:content` of cause `navigate` fire, and none of cause `block`

### Requirement: Event for blocks rendered again
After blocks rendered again in the browser, the runtime SHALL dispatch `templstack:content` of cause `block`, once per update of the page's state and after every binding of the update ran. It SHALL list the rows of a block's loop that were added or changed or, when the markup outside rows or the whole region was rendered, the region's top-level elements alone, which hold every row; each element once, in document order, only while it is still in the page, and none inside another listed element, across the blocks of the update too. An untouched row, a removed row and an element a later run of the update removed SHALL NOT be listed. A render that changed nothing in the page SHALL dispatch nothing. A block's first run SHALL NOT report. A listener SHALL NOT start a render: what it changes on the page is not watched.

#### Scenario: Rows added and changed
- **WHEN** an update changes one row, adds another and removes a third
- **THEN** one event lists the changed and the added row; the untouched row is the same element and is not listed

#### Scenario: Two blocks in one update
- **WHEN** one update renders a row block and another block
- **THEN** one event lists both, in document order

#### Scenario: One event per update
- **WHEN** two writes happen in one task, and later three updates in three tasks
- **THEN** the first makes one event and the three make three

#### Scenario: Nothing changed
- **WHEN** a render of equal rows leaves the page as it was
- **THEN** no event is dispatched and nothing was parsed

#### Scenario: Markup outside rows
- **WHEN** the markup of a block outside its rows renders again
- **THEN** the event lists the region's top-level elements, the morphed ones, kept, and not the rows inside them (`browser/test/contentEvent.nested.test.mjs`)

#### Scenario: A block rendered whole
- **WHEN** a block whose branches differ is rendered whole, in either branch
- **THEN** the event lists the region's top-level elements

#### Scenario: Removed by a later run
- **WHEN** a run of the update adds a row and a later run of the same update removes it
- **THEN** one event is dispatched, without that row

#### Scenario: First run
- **WHEN** the page is bound
- **THEN** no event of cause `block` is dispatched

#### Scenario: A resource's answers
- **WHEN** four answers of a resource arrive, three changing rows and the last equal to the one before
- **THEN** three events of cause `block` are dispatched, one for each changing answer

#### Scenario: A listener that marks elements
- **WHEN** a listener sets attributes on the listed elements
- **THEN** the marks of an untouched row stay, the next update renders, and a morphed row has the render's attributes, except those `Keep` names

#### Scenario: A listener that throws
- **WHEN** a listener of `templstack:content` throws
- **THEN** the error is reported and the next updates still render and announce

#### Scenario: Rows alone changed
- **WHEN** the rows of a block changed and its markup outside the rows did not
- **THEN** the event lists the changed rows (`contentEvent.nested.test.mjs`)

#### Scenario: Another block's element inside a listed one
- **WHEN** one update lists an element of one block and another block's element that contains it, in either order
- **THEN** the event lists the containing element and the elements outside it, in document order, and not the inner one (`contentEvent.nested.test.mjs`)
