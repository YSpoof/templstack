## MODIFIED Requirements

### Requirement: Leave guards of the layouts
While a page region is on screen, an in-place navigation SHALL first ask
the guards inside the region. A layout's guard SHALL be asked once the
answer shows a body swap or the navigation falls back to a document load,
not for a redirect; a back or forward SHALL ask every guard up front. A
visitor who refuses SHALL keep the page.

#### Scenario: Layout guard on a page swap
- **WHEN** a guard of a layout is true and the visitor follows a link to a page of the same frame
- **THEN** no confirmation appears and the layout stays

#### Scenario: Layout guard on a body swap
- **WHEN** a guard of a layout is true and the destination has another frame
- **THEN** the confirmation appears once the answer arrived, and a refusal keeps the page

#### Scenario: Layout guard before a document load
- **WHEN** a guard of a layout is true and the destination answers with an HTTP redirect, another head, another build or a network failure
- **THEN** the confirmation appears; accepted, the layout's leave work runs before the document loads

#### Scenario: Back or forward with a layout guard
- **WHEN** a guard of a layout is true and the visitor goes back under the Navigation API
- **THEN** the confirmation appears before anything is fetched

## ADDED Requirements

### Requirement: A layout's shards catch up
On a region swap, a layout's shard instance whose content was replaced
since its frame was rendered SHALL take the destination's rendered content
of that instance without a request, or, when the destination holds its
placeholder or the shard is live, ask again at once. An instance not
replaced since SHALL be left alone.

#### Scenario: Deferred menu after a sign-out
- **WHEN** a layout's deferred menu loaded signed in and a form in the page signs out and redirects within the frame
- **THEN** the menu asks again and shows the signed-out content

#### Scenario: Shard untouched
- **WHEN** a layout's shard was not replaced since its frame and the visitor navigates within the frame
- **THEN** nothing is requested and its nodes stay

### Requirement: No page swap for another visitor
A destination rendered for another visitor tag than the page on screen
SHALL replace the body.

#### Scenario: Signed in as someone else
- **WHEN** the destination announces another visitor tag and the same frame digest
- **THEN** the body is replaced

### Requirement: A layout's URL state follows the address
After a region swap, a layout's URL-state signals SHALL take the values of
the new address, their initial values where it holds none.

#### Scenario: Parameter gone
- **WHEN** the layout's `tab` is `y` and the visitor follows a link to `/b` within the frame
- **THEN** `tab` is its initial value and the address stays `/b`

### Requirement: A region in a table is none
A region whose comments stand directly in a `table`, `thead`, `tbody`,
`tfoot`, `tr`, `colgroup` or `select` SHALL count as no region.

#### Scenario: Layout places children in a table
- **WHEN** the parser moved a page's paragraphs out of a region placed in a table
- **THEN** the navigation replaces the body
