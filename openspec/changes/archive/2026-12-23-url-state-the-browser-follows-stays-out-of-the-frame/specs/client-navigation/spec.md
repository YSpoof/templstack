## ADDED Requirements

### Requirement: URL state the browser follows stays out of the frame
In the frame of a page, the value of URL state (`rx.Query`, `rx.QueryFlag`,
a handle's `Use`) declared outside the page region SHALL NOT count where the
browser follows it: each span a marker renders from it (a reactive text, an
attribute's value, a class toggle, a style property, an input binding's value
or checked, a rewritten derived value) SHALL count by its marker alone, as
after a region swap the browser sets the signal to the value of the
destination's address and renders the marker again. So a link, a form or a
write that changes such a key keeps the layouts, and the page region alone
is replaced. This SHALL hold for a page that names its visitor and for one
that does not, as the value is the address's; live state, live shards and
live resources beside it SHALL stay out of the frame only for a page that
names its visitor. The table entry of such URL state SHALL count as its
identity, its type and its whole binding (key, initial value and the words
`flag`, `shared` and `render`), without its value. URL state among a block's
captures SHALL NOT leave the block's body out, for any visitor, as the body
may show what is no capture of the block, such as data of the visitor that
changed: the body and the `State` declared in it SHALL count, and the body is
replaced when what it renders differs. The body and its `State` SHALL be left
out only when live state or a live resource is among the block's captures, on
a page that names its visitor. A marker of the other kinds inside a counted
body (a reactive text, an attribute, class, style, input binding or rewritten
derived value) SHALL still be left out as outside a block. A snapshot SHALL count by its initial
value, which the server renders.

#### Scenario: Only the address differs
- **WHEN** two renders of a layout differ only in the address's query, and the layout shows its URL state as a text, an attribute, a class toggle, a style value, an input's value, a checkbox's checked, a rewritten derived value or through a handle's `Use`, on a page that names its visitor and on one that does not
- **THEN** their frame digests are equal

#### Scenario: Something else beside it differs
- **WHEN** the address is the same and another value beside the URL state differs: written text, another capture, the marker's expression, a static attribute, class or style property
- **THEN** the frame digests differ

#### Scenario: A derived value not rewritten
- **WHEN** a marker captures a derived value over URL state that the generator did not rewrite
- **THEN** its span is not left out

#### Scenario: A block on URL state counts
- **WHEN** a layout's block over URL state calls a component at one address and renders nothing at another, the component showing a resource read in plain Go, a plain read of the request or a `State` seeded from the request, on a page that names its visitor and on one that does not
- **THEN** the open and the closed block's frame digests differ, and so do those of the open block before and after the data it shows changed; with the block closed, they are equal at addresses that differ and whatever that data is

#### Scenario: A block on live state and URL state
- **WHEN** a layout's block captures live state and URL state and renders a component at one address only
- **THEN** the two addresses share the frame digest on a page that names its visitor, and not on one that names none

#### Scenario: A marker in a counted block
- **WHEN** a layout's block over URL state renders a reactive text of it, and two addresses differ only in the value that text shows, on a page that names its visitor or none
- **THEN** their frame digests are equal, and both differ from the closed block's

#### Scenario: The entry
- **WHEN** a layout's marker captures URL state, on a page that names its visitor or none
- **THEN** its frame entry is its identity, type and binding without the value

#### Scenario: Another binding
- **WHEN** two layouts show the same text over signals that differ in the key, the initial value, the word `flag`, `shared` or `render`, or one is a `State` or a snapshot
- **THEN** their frame digests differ

#### Scenario: A snapshot
- **WHEN** a layout shows a snapshot and two renders differ in the address, and then in the snapshot's initial value
- **THEN** the address leaves the frame digest as it is and the initial value changes it

#### Scenario: The page sets a shared key
- **WHEN** a layout and its page use one handle, the layout binds an input to it and the page sets it on the server
- **THEN** two addresses that differ in the key share the frame digest

#### Scenario: A navigation between two keys
- **WHEN** a navigation in place goes between two addresses that differ only in the key of a layout's bound input
- **THEN** a server navigation's page announces the frame digest of the page on screen, and a view navigation gets the frame document, not the page whole

### Requirement: Where a layout's URL state still counts
The frame digest SHALL count a layout's URL state where the browser does not
follow it: a plain Go read, a shard's argument (with its whole entry), a
resource read with it, the selected option of a bound `<select>`, the text of
a bound `<textarea>`, and, beside a span left out, every other byte, the
marker's expression and its other captures, whatever live state, URL state or
live resource is captured with them. A signal the server `Set` during
the render (URL state, live state or a `State`) SHALL count whole, its value
in its entry, and every span or block body rendered from then on that
captures it, directly or through a derived value, SHALL count in full, also one whose marker or
derived value was made before the `Set`, as the span may show a value the
table does not hold. A span written before the `Set` SHALL stay left out. A
span or block body that captures a form, directly or through a derived value,
SHALL count while the page shows that form instance's outcome, as the values
the form gives back are in no capture and no entry the frame counts.

#### Scenario: A plain Go read
- **WHEN** a layout writes its URL state as plain text, or captures a value read from it, and two addresses differ in the key
- **THEN** the frame digests differ, on a page that names its visitor and on one that does not

#### Scenario: A shard's or a resource's argument
- **WHEN** a layout's shard takes URL state, or a layout reads a resource with its value, and two addresses differ in the key
- **THEN** the frame digests differ

#### Scenario: A select and a textarea
- **WHEN** a layout binds a `<select>` or a `<textarea>` to URL state and two addresses differ in the key
- **THEN** the frame digests differ

#### Scenario: Set on the server
- **WHEN** a layout sets its URL state on the server, before its marker, after it, at one of the two addresses only, or to the value it holds
- **THEN** the two addresses' frame digests differ

#### Scenario: A capture set beside a followed value
- **WHEN** a layout sets a `State` it has shown, to another value in each of two renders, and then renders a text, an attribute, a style value or a class toggle over it and over URL state or live state, on a page that names its visitor or none
- **THEN** their frame digests differ

#### Scenario: Made before the Set
- **WHEN** a derived value or a marker's component is made over a `State` and URL state or live state, the layout then sets the `State`, and the span is rendered, from another value of the `State` in each of two renders
- **THEN** their frame digests differ

#### Scenario: A signal set on the server is followed no more
- **WHEN** a marker captures a `State`, URL state or live state the server `Set`, directly or through a derived value, beside or in place of URL state
- **THEN** its span is not left out, while a marker over URL state that was not set still is

#### Scenario: A form's values
- **WHEN** a span over URL state or live state also captures a form and shows its submitted value, and two answers with the form's outcome give back different values
- **THEN** their frame digests differ, and without an outcome two addresses share one

#### Scenario: Another form instance
- **WHEN** the render shows a form instance's outcome and a marker captures that instance, directly or through a derived value, or another instance
- **THEN** the span is left out only for the other instance

#### Scenario: The body is replaced
- **WHEN** a navigation in place goes between two addresses that differ in a key the layout reads in plain Go
- **THEN** a server navigation's page announces another frame digest, and a view navigation gets no frame document

### Requirement: A kept layout follows a key it shows through markers
A change of a key that a layout shows only through markers the browser
follows SHALL keep the layouts, whether a link, a back or forward, a GET form
or a write of the key brings it: the page region alone SHALL be replaced,
and the kept layout SHALL show the value of the address reached. Text the
visitor typed into the layout's bound field ahead of the answer SHALL stay.
A key the layout's frame counts (requirement "Where a layout's URL state
still counts") replaces the body. A `ui.Form` in a layout without `ui.Action`
writes the current address into its `action`, so its layout renders otherwise
at another address and a navigation under that layout that changes the
address, the query alone too, replaces the body.

#### Scenario: A link
- **WHEN** a layout shows `q` as a text and in a bound box, and the visitor follows links to the same page with another `q`, to another page of the layout with a third and to an address without it
- **THEN** each swap is `page`, the layout's text, box and `State` are the same, and the layout's text and box and the page's text show the address reached (`browser/test/navigate.layoutKey.test.mjs`: `after a link the kept layout's text and box show the destination's value`)

#### Scenario: Back to a kept layout
- **WHEN** the visitor follows such a link and goes back
- **THEN** the region alone is replaced both times and the kept layout shows the entry's value (`browser/test/navigate.layoutKey.test.mjs`: `back shows the entry's value in the kept layout`)

#### Scenario: A write by the layout's box
- **WHEN** the visitor types into the layout's box bound to a render key of the page
- **THEN** the page is asked for once, the region alone is replaced, and the box stays the same with its text and caret (`browser/test/navigate.layoutKey.test.mjs`: `a write by the layout's box renders the page alone, the box as it was`)

#### Scenario: Typed ahead of the answer
- **WHEN** the visitor types more into that box while the render's request is under way
- **THEN** the text and the caret stay after the swap, and the page is rendered next for the whole text (`browser/test/navigate.layoutKey.test.mjs`: `text typed into the layout's box ahead of the render survives it and is rendered next`)

#### Scenario: The page's view renders the write
- **WHEN** the page's view renders the write
- **THEN** its data is asked for and no page, and the layout, its box and its caret stay alike (`browser/test/navigate.layoutKey.test.mjs`: `where the page's view renders the write, no page is asked for and the layout stays alike`)

#### Scenario: The followed key and the read one in a browser
- **WHEN** in Chrome, under both drivers and both navigation modes, the visitor types into a layout's box whose key the layout shows through markers alone, and into one whose key the layout reads in a `{{ }}` statement too
- **THEN** for the first the swap is `page` and the box element, its text, caret and focus and the layout's `State` stay; for the second the swap is `body`, rendered by the server, the layout's `State` starts again and the box keeps its text, caret and focus (`internal/browsercases` `TestLayoutBoxWritesARenderKey`)

#### Scenario: The example's filter
- **WHEN** in Chrome the visitor types into the filter box of the layout of `examples/page_modes`, whose key the report page reads in a statement
- **THEN** each render's swap is `page`, the box is the same element, the page's counter is kept, and where views navigate no page is asked for (`examples/page_modes` `TestTypingRendersTheReportAgain`, the `filter` cases)

## MODIFIED Requirements

### Requirement: Live state stays out of the frame
In the frame of a page that names its visitor, a signal made with
`LiveState` SHALL count by identity and type, and each span the browser
renders from it SHALL count by its marker alone. A `LiveState` the server
`Set` during the render SHALL count whole, its value too. A span or block
body rendered from then on that captures any signal the server `Set`, or that
captures a form whose outcome the page shows, directly or through a derived
value, SHALL count in full (requirement "Where a layout's URL state still
counts").

#### Scenario: Only the live value differs
- **WHEN** two renders differ only in a layout live state's value, shown as text, attribute, class toggle, style value, binding, block body or rewritten derived value
- **THEN** their frame digests are equal

#### Scenario: Another capture differs
- **WHEN** another value the same expression or block captures differs
- **THEN** the frame digests differ

#### Scenario: Read where the browser does not follow it
- **WHEN** the live value is rendered as plain text, a shard's argument or a derived value not rewritten
- **THEN** the frame digests differ

#### Scenario: Placed twice
- **WHEN** a layout places one component twice over the same live state, so each marker is written twice, and two renders differ only in its value
- **THEN** their frame digests are equal

#### Scenario: Counts differ
- **WHEN** the frame holds a marker over live state more times than places rendered it, such as one attribute value spread on two elements
- **THEN** no copy is left out and the frame digests differ

#### Scenario: Kept value
- **WHEN** a page swap keeps a layout whose live state the destination starts from another value
- **THEN** the signal keeps the browser's value and its bindings do not run

#### Scenario: The new region reads a kept layout signal
- **WHEN** a marker of the new page region (text, attribute, block) captures a layout signal, not URL state, whose browser value differs from the one the destination declares
- **THEN** it shows the browser's value at once

#### Scenario: Live state inside a shard
- **WHEN** a layout's shard that is not live declares live state, and two renders differ only in its value
- **THEN** their frame digests differ

#### Scenario: A block's rows
- **WHEN** a layout's block over live state renders rows with markers over it
- **THEN** the render notes one cut, whatever the number of rows

#### Scenario: Set on the server
- **WHEN** a marker captures live state the server `Set`, or a layout sets a `State` it has shown and then renders a span over it and live state
- **THEN** the span is not left out, and two renders that differ in the value set have different frame digests

#### Scenario: A block over a set signal
- **WHEN** a layout sets a `State` it has shown and then renders a block whose captures are it and live state, from another value in each of two renders
- **THEN** their frame digests differ

#### Scenario: A block over a form's outcome
- **WHEN** a layout's block captures live state and a form and shows the submitted value, and two answers with the form's outcome give back different values
- **THEN** their frame digests differ

#### Scenario: A live state's entry after a Set
- **WHEN** the server sets live state before or after its first capture, on a page that names its visitor
- **THEN** its frame entry holds its value

### Requirement: Values leave the frame for a named visitor
The frame digest SHALL leave out live shards' content, live state's values
and live resources' values only for a page that names its visitor. The value
of URL state, the address's and not one visitor's, SHALL be left out for a
page of no named visitor too, in a marker's span and in its entry; URL state
alone SHALL leave no block's body out, for any visitor (requirement "URL
state the browser follows stays out of the frame"). What
may be one visitor's beside it, in the same marker or block too, SHALL still
count for such a page.

#### Scenario: No visitor named
- **WHEN** two pages that name no visitor differ in a layout live shard's content or live state's value
- **THEN** their frame digests differ

#### Scenario: Deferred live shard of no named visitor
- **WHEN** a page swap to a page of no named visitor keeps a loaded deferred live shard
- **THEN** it asks again

#### Scenario: URL state beside what is one visitor's
- **WHEN** a layout shows URL state beside, or in one marker or block with, live state, a live resource or a live shard's content, and two renders differ in the address alone, and then in the live value alone
- **THEN** the address never makes the frame digests differ, and the live value makes them differ only on a page that names no visitor
