## MODIFIED Requirements

### Requirement: What a refresh keeps
A refresh SHALL carry only the value of a two-way binding (`Bind`,
`BindField`, `BindAt`, `BindGroup`, a bound `details`) on an element with a
non-empty `id`, when the value differs from the one the old page's server
render gave that binding; a radio group is carried through its checked
radio's `id`. Writes that `Lazy` or `Debounce` fields hold back SHALL be made
before the fetch and again before the values are read.

What was entered, opened or focused is the visitor's. A page takes it from the
page it replaces only when both have the same visitor tag
(`data-templstack-visitor` on the runtime's script element; two pages without
one have the same), or when the page replaced named no visitor (what was typed
while signed out goes into the page of the one who signed in). A page a shared
cache may keep (tag `?`) counts as a visitor of its own. A page whose tag cannot
be read, its own script elements disagreeing, takes nothing. A page that does
not take it SHALL get none of what this requirement and the ones on focus,
dialogs and popovers carry: a refresh into it SHALL keep the scroll position
alone, no value is read from the page replaced, and a move written on that page
and not yet started is dropped. What the address and the browser's storage hold
it shows as any load of that address would. The same rule holds for the refresh a
gone session asks for, and for the render after a write of a render key
(capability `url-state`, "What a render after a write keeps").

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

### Requirement: What a refresh does not keep
A control without an `id` or without a binding, an optimistic value, state
set by handlers other than an open dialog or popover, and a deferred or lazy
shard not loaded when the refresh ends SHALL NOT be carried. Into a page that
does not take what was entered (requirement "What a refresh keeps"), nothing
but the scroll position SHALL be carried.

#### Scenario: Control without an id
- **WHEN** the visitor typed into a bound control without an id and the page is refreshed
- **THEN** the control shows the server's value

#### Scenario: Nothing for another visitor
- **WHEN** text was entered, a modal dialog is open and a field in it has the focus, and the refresh is answered with another visitor's page
- **THEN** the new page shows the server's values, with no dialog open and no focus in it (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)

### Requirement: Focus after a refresh
Focus and selection SHALL return to the element with the same `id`, after
open dialogs are opened again, also when that element has the focus
already; an element without an `id` is not found again. In a page that does not
take what was entered (requirement "What a refresh keeps"), neither focus nor
selection SHALL be put anywhere by the refresh.

#### Scenario: Focused field
- **WHEN** the visitor's cursor is in a field with an id and the page is refreshed
- **THEN** the new field of that id is focused with the same selection

#### Scenario: Focused field without an id
- **WHEN** the focused control has no id and the page is refreshed
- **THEN** the focus does not move to its new counterpart

#### Scenario: Field in a reopened dialog
- **WHEN** the visitor selected text in a field with an id inside an open modal dialog with an id and the page is refreshed
- **THEN** the dialog is open and modal again, and the field has the focus, the text and the selection

#### Scenario: Another visitor's page
- **WHEN** a field with an id inside an open dialog has the focus and the refresh is answered with another visitor's page
- **THEN** the new field of that id does not get the focus (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)

### Requirement: Open dialogs and popovers after a refresh
At the swap a refresh SHALL note each open `<dialog>`, modal or not, and each
shown popover whose non-empty `id` no other element has. After the new page
is bound, it SHALL open the new page's only element with that `id` and the
same tag the same way (`showModal`, `show`, `showPopover`), in document
order; a refused call SHALL leave it closed. It SHALL NOT open one the new
render carries `hidden` (its state was reset: open, it would sit in the top
layer with nothing on screen), nor one the new page's own code opened. In a page
that does not take what was entered (requirement "What a refresh keeps"), the
refresh SHALL open none.

#### Scenario: Modal dialog kept
- **WHEN** a modal dialog with a unique id is open and the page is refreshed
- **THEN** the new page's dialog with that id matches `:modal`

#### Scenario: Popover and non-modal dialog kept
- **WHEN** a popover and a dialog opened with `show()` are shown, each with a unique id, and the page is refreshed
- **THEN** the new popover matches `:popover-open` and the new dialog is open, not modal

#### Scenario: Not found again
- **WHEN** an open dialog has no id, or its id repeats, or the new page lacks the id, gives it to another tag, or drops the popover attribute
- **THEN** nothing is opened for it and the refresh goes on

#### Scenario: Rendered hidden
- **WHEN** a popover and a modal dialog are open and the new page renders both with `hidden`, a third popover without it, and opens a fourth itself
- **THEN** the hidden popover and dialog stay closed, the third opens again and the fourth stays open as the page opened it (`browser` `carryView.test.mjs`, "a dialog or popover whose new render is hidden is not opened again"; in Chrome `browser/e2e` `refreshhidden_e2e_test.go`)

#### Scenario: Another visitor's page
- **WHEN** a modal dialog with a unique id is open and the refresh is answered with another visitor's page
- **THEN** the new page's dialog with that id is not opened (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)
