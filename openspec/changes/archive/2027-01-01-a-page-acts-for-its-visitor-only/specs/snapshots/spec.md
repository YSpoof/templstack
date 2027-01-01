## ADDED Requirements

### Requirement: A page with another visitor's content stores no snapshot
While the page on screen holds another visitor's content (capability
`browser-runtime`, "A page with another visitor's content sends no act"),
leaving it and hiding the document SHALL store no record, and SHALL remove the
record of its entry.

#### Scenario: Leaving such a page
- **WHEN** a page that got another visitor's content is left by a navigation in place
- **THEN** its entry has no record

## MODIFIED Requirements

### Requirement: Pages name their visitor
Every page SHALL name its visitor on the framework's script element
(`data-templstack-visitor`): the first 16 hexadecimal digits of the SHA-256 of
a fixed prefix and the session's id, or of the name `ui.SnapshotVisitor` gave,
absent without either. The digest's first bit SHALL be cleared for a session's
id and set for a name, so the first digit, 0 to 7 or 8 to f, tells which of the
two a tag is compared with (capability `sessions`, "A request of a page is
compared with its request's visitor"). Reading the session for it SHALL NOT
change the answer's headers.

#### Scenario: Page a shared cache may keep
- **WHEN** the application set `Cache-Control: public, max-age=600` before the page's handler and the request carries a session cookie
- **THEN** the page carries the tag `?`, and the runtime stores and restores nothing there and keeps the records

#### Scenario: Own session cookie without a name
- **WHEN** in development mode a page declares a `Snapshot` for a request with cookies but no framework session and no call of `ui.SnapshotVisitor`
- **THEN** the log reports it once, naming `ui.SnapshotVisitor`

#### Scenario: Session of the application's own
- **WHEN** the application's middleware calls `ui.SnapshotVisitor(ctx, id)` with its session's id
- **THEN** the page's tag is the digest of that id

#### Scenario: A name beside the framework's session
- **WHEN** in development mode a render has both a name `ui.SnapshotVisitor` gave and the framework's session
- **THEN** the log reports once that the name replaces the session's visitor

#### Scenario: A session's tag and a name's
- **WHEN** the same text is taken as a session's id and as a name
- **THEN** the two tags differ in the first digit alone, 0 to 7 for the session and 8 to f for the name (`ui` `TestVisitorTagKinds`)

### Requirement: SnapshotVisitor in a directory's middleware
A directory's middleware MAY call `ui.SnapshotVisitor` for every request it
runs on, outside a page's render too: on the resource endpoint, in a page data
request, in a view navigation and on the riders of a procedure's and a form's
answer it SHALL not panic and the answer SHALL be that of the same request
without the call (status, header with no `Set-Cookie`, body), but for what the
visitor check says of a request whose page names another visitor (capability
`sessions`). What the chain of a riding read names SHALL NOT replace the
request's visitor. A view navigation
SHALL name the visitor the page on screen is of by now, so the frame
matches, and one sent from a page of another visitor SHALL be answered as the
page's `GET` navigation. At a live connect the chain SHALL return and leave the
open frame as it is. In a wrapper around `Handler()`, which runs before the
request's record exists, `ui.SnapshotVisitor` SHALL panic, naming itself and
saying that the context belongs to no request the framework serves, before any
answer is written.

#### Scenario: Off a page render
- **WHEN** a resource's chain names the visitor, for the endpoint, a page data request, a view navigation and the riders
- **THEN** each answer equals the same request's without the call, no failure is told (`ui` `TestSnapshotVisitorInChainOutsideARender`)

#### Scenario: Another visitor
- **WHEN** a view navigation is sent as from a page that names no visitor to a page whose chain names one
- **THEN** the answer is the `GET` navigation's (`ui` `TestSnapshotVisitorInChainViewNavigationOfAnotherVisitor`)

#### Scenario: A live connect
- **WHEN** a connection lists a resource whose chain names the visitor
- **THEN** the open frame equals that of the connection without the call (`ui` `TestSnapshotVisitorInChainAtLiveConnect`)

#### Scenario: In a wrapper
- **WHEN** a wrapper around `Assets()` or a page calls it
- **THEN** it panics with `ui.SnapshotVisitor: the context belongs to no request the framework serves`, and nothing was written (`ui` `TestSnapshotVisitorInWrapperPanics`)

### Requirement: Snapshots belong to one visitor
Each record SHALL carry the tag the page that stored it is of by then, the one
it sends: adopted from an answer or else the one it was rendered with. It SHALL
be restored only into a page of that tag; a page of another person, shown in
place or loaded as a document, SHALL drop every record at once (capability
`client-navigation`, "No page swap for another visitor", says which page shown
in place is the same person's).

#### Scenario: Another visitor in the tab
- **WHEN** visitor A types a draft, signs out, visitor B signs in in the same tab and goes back to the entry
- **THEN** B's page shows the server's value and A's records are gone from the storage

#### Scenario: A page that became a visitor's
- **WHEN** someone signed in on a page of no one that stayed, typed a draft, and goes to another page and back
- **THEN** the draft comes back to a page of theirs and to no other (`browser/test/navigate.snapshot.test.mjs`: `history: a draft of a page that became a visitor's comes back to that one's page`, `history: a draft of a page that became a visitor's comes back to no page of ""`, `history: a draft of a page that became a visitor's comes back to no page of "vb"`, and `api: ...`)
