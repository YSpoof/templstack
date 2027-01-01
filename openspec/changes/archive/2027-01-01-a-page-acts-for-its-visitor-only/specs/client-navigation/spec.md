## MODIFIED Requirements

### Requirement: No page swap for another visitor
A destination SHALL replace the page region alone, and keep the kept elements,
only where it was rendered for the person the page on screen is of by now: its
visitor tag is the one that page sends, adopted from an answer or else the one
it was rendered with, or, while the page still takes tags, one it held before,
as after a renewal of the same person's session (capability `browser-runtime`,
"A page adopts a new tag only along its own"). Any other destination SHALL
replace the body. So SHALL, its layouts and kept elements too, every page shown
in place, a refresh's too and whatever its tag and frame, while the page on
screen holds another visitor's content (capability `browser-runtime`, "A page
with another visitor's content sends no act"), or was rendered for no one and
has taken a tag since, as it may show what no one sees. A view navigation from
a page in either of these two states SHALL name no frame, so that the whole
page is the answer.

#### Scenario: Signed in as someone else
- **WHEN** the destination announces another visitor tag and the same frame digest
- **THEN** the body is replaced

#### Scenario: A page with another visitor's content
- **WHEN** a layout's part of the page got another visitor's content, and the visitor follows a link to a page of the same frame and tag, or refreshes the page
- **THEN** the body is replaced in place, the mark is gone and the page acts again (`browser/test/visitor.mixed.test.mjs`: `a navigation replaces a page with another visitor's content whole, its layouts too, and the page acts again`, `a refresh replaces a page with another visitor's content whole, its layouts too, and the page acts again`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page with another visitor's content names no frame and replaces the page whole`; `browser/e2e/visitor` `TestVisitorLockedPageReplacedWhole`)

#### Scenario: A renewed session
- **WHEN** a page whose session was renewed goes to a page of the new tag, or to one rendered for the old tag that was on its way
- **THEN** the layouts and kept elements stay (`browser/test/visitor.now.test.mjs`: `after a renewal the next page keeps the layouts, and the kept elements where it has others`, `a page on its way when the session was renewed is the same person's: the layouts stay, and the page sends the new tag`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page whose session was renewed names the new tag and keeps its layouts`)

#### Scenario: A page that takes no tag any more
- **WHEN** a renewed page whose act then started another session goes to a page
- **THEN** its layouts stay for the tag it sends alone (`browser/test/visitor.now.test.mjs`: `a page that takes no tag any more keeps its layouts for the tag it sends alone`)

#### Scenario: A page of no one that became a visitor's
- **WHEN** someone signed in on a page of no one that stayed, and the next page is theirs or no one's
- **THEN** it replaces the body, and later pages of theirs keep the layouts (`browser/test/visitor.now.test.mjs`: `a page of no one that became ann's: her next page brings its own layouts`, `a page of no one that became ann's, then a page of no one with the same layouts: nothing of hers stays, nor goes into bob's`, `a page of no one that became ann's, then a page of no one with other layouts: nothing of hers stays, nor goes into bob's`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page of no one that became ann's names her, and no frame`)

### Requirement: What a refresh keeps
A refresh SHALL carry only the value of a two-way binding (`Bind`,
`BindField`, `BindAt`, `BindGroup`, a bound `details`) on an element with a
non-empty `id`, when the value differs from the one the old page's server
render gave that binding; a radio group is carried through its checked
radio's `id`. Writes that `Lazy` or `Debounce` fields hold back SHALL be made
before the fetch and again before the values are read.

What was entered, opened or focused is the visitor's. A page takes it from the
page it replaces only when its visitor tag
(`data-templstack-visitor` on the runtime's script element; two pages without
one have the same) is the one the page replaced is of by now, the one that page
sends: adopted from an answer (capability `browser-runtime`, "A page adopts a
new tag only along its own") or else the one it was rendered with; or when the
page replaced is still no one's (what was typed while signed out goes into the
page of the one who signed in). A page a shared
cache may keep (tag `?`) counts as a visitor of its own. A page whose tag cannot
be read, its own script elements disagreeing, takes nothing. A page that does
not take it SHALL get none of what this requirement and the ones on focus,
dialogs and popovers carry: a refresh into it SHALL keep the scroll position
alone, no value is read from the page replaced, and a move written on that page
and not yet started is dropped. What the address and the browser's storage hold
it shows as any load of that address would. The same rule holds for the refresh a
gone session asks for, and for the render after a write of a render key
(capability `url-state`, "What a render after a write keeps"). A page that holds
another visitor's content (capability `browser-runtime`, "A page with another
visitor's content sends no act") gives nothing to any page, one of its own tag
too.

#### Scenario: Typed text kept
- **WHEN** the visitor typed "hello" into a field with an id bound to a signal whose server value was "" and the page is refreshed
- **THEN** the new field of that id shows "hello", and a text the visitor did not change shows the server's new value

#### Scenario: Lazy field
- **WHEN** a field bound with `Lazy` holds text typed while the page was fetched
- **THEN** the text is written before the values are read, and kept

#### Scenario: Handler state
- **WHEN** a handler set a signal that no control binds and the page is refreshed
- **THEN** the new page shows the server's value

#### Scenario: The same visitor
- **WHEN** a page with a bound textarea, checkbox, select and `Lazy` field, an open modal dialog with a focused field and a scrolled window is refreshed, typed into the `Lazy` field while the page is fetched, and the answer is of the same visitor tag, of no tag on both sides, or of a visitor where the page replaced named none
- **THEN** the values, the open modal dialog, the focus and the scroll position are kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: the same visitor: kept`, `refresh: an application without sessions, no tag on either page: kept`, `refresh: typed while signed out, then signed in: kept`)

#### Scenario: Another visitor's page
- **WHEN** that page is refreshed and the answer is of another visitor's tag, or names no visitor after one that did
- **THEN** the server's values show, no dialog is open, the field of the dialog has no focus and the scroll position is kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`, `refresh: signed out meanwhile: the server's values`)

#### Scenario: Pages a shared cache may keep
- **WHEN** the refresh goes from a `?` page to a `?` page, from a page that names no visitor to a `?` page, from a `?` page to a visitor's, or from a visitor's page to a `?` page
- **THEN** the first two keep what was entered and the last two the scroll position alone (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: pages a shared cache may keep: kept`, `refresh: from a page that names no one to one a shared cache may keep: kept`, `refresh: from a page a shared cache may keep to a visitor's: the server's values`, `refresh: from a visitor's page to one a shared cache may keep: the server's values`)

#### Scenario: A tag that cannot be read
- **WHEN** the refresh's answer has a tag that cannot be read, the page replaced having the same or naming no visitor
- **THEN** the server's values show and the scroll position is kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a tag that cannot be read, on both pages: the server's values`, `refresh: from a page that names no one to one whose tag cannot be read: the server's values`)

#### Scenario: A session gone
- **WHEN** a gone session's refresh is answered with a page of the same visitor, or of another
- **THEN** the first keeps what was entered and the second the scroll position alone (`browser/test/navigate.refreshVisitor.test.mjs`: `a session gone: its refresh, answered with a page of alice, follows the same rule`, `a session gone: its refresh, answered with a page of bob, follows the same rule`)

#### Scenario: The visitor the page is of by now
- **WHEN** a page of no one that became alice's by an answer is refreshed into bob's, hers or no one's, alice's page with a renewed session into hers, or alice's page where bob's session started in place into bob's
- **THEN** only a page of the tag it sends by then takes what was entered (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a page of no one that became alice's, to bob's: the server's values`, `refresh: a page of no one that became alice's, to hers: kept`, `refresh: a page of no one that became alice's, to one of no one: the server's values`, `refresh: a page of alice's whose session was renewed, to hers: kept`, `refresh: a page of alice's where bob's session started in place, to bob's: the server's values`; `browser/e2e/visitor` `TestVisitorTypedAfterASignInThatStays`)

#### Scenario: A locked page
- **WHEN** a page that got another visitor's content is refreshed, into a page of its own tag or of another
- **THEN** it takes nothing (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a locked page of alice's, to hers: the server's values`, `refresh: a locked page of alice's, to bob's: the server's values`)

### Requirement: A kept element stays with its visitor
The elements marked to be kept (`Keep()`) that a navigation in place pairs with
the destination's SHALL be paired only where the destination
was rendered for the person the page left is of by now, as "No page swap for
another visitor" says.
When the destination is a page of another visitor (a sign-out or a
sign-in shown in place), the destination's own element SHALL be shown and the
node rendered for the visitor before SHALL NOT be carried into it, as the
layouts' state and the snapshots are dropped there.

#### Scenario: Another visitor
- **WHEN** a page with a kept `<aside id="panel">` is navigated in place to two pages of the same visitor and then to a page of another visitor, each with its own panel
- **THEN** the panel is the same node after the first two, and the destination's own panel after the third (`browser` `navigate.keepVisitor.test.mjs`: `a kept element stays with its visitor: a page of another visitor shows its own`)

#### Scenario: A renewal is the same person's
- **WHEN** a page whose session was renewed goes to a page with other layouts and the same kept element
- **THEN** the element is the same node, and a page of someone else shows its own (`browser/test/visitor.now.test.mjs`: `after a renewal the next page keeps the layouts, and the kept elements where it has others`)
