## MODIFIED Requirements

### Requirement: Keep in a block
A block SHALL build with `Keep` in its body; a page's view SHALL not (see
`page-views`). When a block renders again in the browser, a row (or element)
whose render did not change SHALL be left untouched, and one that changed
SHALL be morphed in place, the same element, taking the render's attributes:
those the render lacks SHALL be removed. An element marked
`{ Keep("class", "data-x")... }` SHALL keep each listed attribute with the
value, or the absence, it has on the page, the whole value: what the new
render adds to it is not shown. An element marked `{ Keep()... }` SHALL be
kept whole: it SHALL NOT be morphed, what a script added in it stays and the
render's changes to it are not shown. A row with a new key SHALL be a new
element; a row that leaves and returns, and an element of a branch that
leaves and returns, SHALL be new elements; the marks of a keyed row SHALL
follow it when rows reorder, while rows without a key keep them by position.
When the whole region renders again the listed attributes SHALL be kept and
the others of every row replaced. An element marked with `Keep` and no
`data-templstack-key` or `id`, or an empty one, SHALL NOT be kept: it follows
its render, and in development mode the console says so once. The
development check of the block's markup SHALL ignore the keep attribute.

#### Scenario: Keep in a block
- **WHEN** a block's element carries `{ Keep()... }`
- **THEN** the block builds (`Markers`)

#### Scenario: Another row changes
- **WHEN** a script marked a row and another row of the block changes
- **THEN** the marked row is the same element and every mark stays

#### Scenario: The row's own content changes
- **WHEN** a marked row of `Keep("class", "data-progress")` changes its text
- **THEN** the row is the same element with the new text, the listed attributes stay and the other attributes a script wrote are removed

#### Scenario: A class the render adds
- **WHEN** the render gives a row marked `Keep("class")` another class
- **THEN** the row keeps the page's whole class value

#### Scenario: A row Keep does not mark
- **WHEN** a script marked a row that carries no `Keep` and the row changes
- **THEN** the row has the render's attributes alone

#### Scenario: Rows reorder
- **WHEN** marked rows are reordered, also changed at once
- **THEN** each element, with its marks, follows its key, and a changed one is morphed in place

#### Scenario: A new key
- **WHEN** a row's key changes
- **THEN** its element is new and the marks are lost

#### Scenario: The whole region again
- **WHEN** the region renders again whole, as another list is shown and back
- **THEN** the keyed rows keep their elements and the listed attributes, the unlisted attributes of every row are replaced, and an unmarked row loses every attribute a script set

#### Scenario: Keep whole on a row
- **WHEN** every row of a block carries `Keep()` and a row's text and class change
- **THEN** the row stays as it is, what a script added in it stays, and no row follows its render

#### Scenario: Keep whole on a container
- **WHEN** a block's container carries `Keep()` and a state it shows changes
- **THEN** its content a script added stays, its own content does not change, and the rest of the block does

#### Scenario: Without a key or an id
- **WHEN** a row marked `Keep` has no `data-templstack-key` and no `id`
- **THEN** it follows its render like any row, and development mode reports once `templstack: block c.3: an element with data-templstack-keep has no data-templstack-key or id, or an empty one; it is not kept`

#### Scenario: Rows without a key
- **WHEN** rows without a key lose the first row's data
- **THEN** the first element stays with its marks and shows the next row's content

#### Scenario: A row removed and added again
- **WHEN** a row leaves the list and returns
- **THEN** its element is new and the marks are lost

#### Scenario: An if branch
- **WHEN** an element of a branch changes content while the branch stays, then the branch ends and returns
- **THEN** the element is morphed in place with its marks kept while it stays, and is a new one after it returns

#### Scenario: The development check
- **WHEN** blocks with `Keep` on rows, whole or listed, and in an if are checked against the server
- **THEN** no difference is reported, the render is parsed once, and a real difference beside the mark is still reported

#### Scenario: Coherence
- **WHEN** keyed rows with `Keep("class", "data-progress")` and a container with `Keep()` change their texts, reorder, lose and gain rows
- **THEN** after each step the browser's markup equals the server's, the mark's token included (the case `KeepRows`)
