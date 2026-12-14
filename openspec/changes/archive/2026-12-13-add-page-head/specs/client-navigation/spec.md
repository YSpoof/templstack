## MODIFIED Requirements

### Requirement: Links that navigate in place
A click on a same-origin `http` or `https` link whose path matches a page of
the application SHALL fetch the destination and replace the document's head
region (requirement "Head region follows the page") and body with the
destination's, without a document load and with nothing written on the link.
The new page's bindings SHALL work as after a normal load. The address bar
SHALL show the destination and a history entry SHALL be added.

#### Scenario: Plain link to a listed page
- **WHEN** a visitor clicks `<a href="/about">` and `/about` is in the page list
- **THEN** the page shows the content of `/about`, the address is `/about`, and no new document was loaded

#### Scenario: New page is interactive
- **WHEN** the destination holds a counter and the visitor clicks its button after navigating
- **THEN** the counter changes

#### Scenario: Link to a path not in the list
- **WHEN** a visitor clicks a same-origin link to `/files/report.pdf`, which matches no page pattern
- **THEN** the browser loads the destination as a new document

## ADDED Requirements

### Requirement: Head region follows the page
When the live head and the destination's head each hold one well-formed head
region, a navigation in place SHALL replace the live region, markers
included, with the destination's, and change nothing else in the head. A
region is well formed when it has exactly one start and one end marker, in
that order, both direct children of `head` and carrying the token of their
own page: the page on screen's, or the token the destination announced.

#### Scenario: Title and description follow
- **WHEN** a visitor follows a link from a post titled `First` with description `A` to a post titled `Second` with description `B`, both inside one layout
- **THEN** the page is shown in place, `document.title` is `Second`, and the head holds one description `meta`, `B`

#### Scenario: Back restores
- **WHEN** the visitor then goes back
- **THEN** `document.title` is `First` and the description is `A`

#### Scenario: Destination without a description
- **WHEN** the destination's region holds a `title` and no description
- **THEN** after the swap the head holds no description `meta`

#### Scenario: Elements added by scripts stay
- **WHEN** a script added a `meta` element to the live head outside the region and the visitor follows a link in place
- **THEN** that `meta` element is still in the head

### Requirement: Title copied without a region
When either head lacks a well-formed head region, a navigation in place SHALL
set the document's title to the destination's and leave the head alone.

#### Scenario: Forged region in the destination
- **WHEN** the destination's head holds a region whose markers carry a token other than the one it announced
- **THEN** the live region stays and the document's title becomes the destination's

#### Scenario: No region
- **WHEN** neither page holds a region and their titles differ
- **THEN** the document's title becomes the destination's and the rest of the head is unchanged

#### Scenario: Region left out of the head by the parser
- **WHEN** the destination's layout writes a `div` in its head before the region, so the parser puts the region in the body
- **THEN** the document's title becomes the destination's and the live region stays

### Requirement: Head marker in the shared table
The kind of the head region's marker comment SHALL be written in the shared
protocol table, and the server's and the browser's values SHALL be checked
against it.

#### Scenario: Marker kinds agree
- **WHEN** the shared tests of the server and of the browser run
- **THEN** both read the head marker kind from the table and fail when their own constant differs
