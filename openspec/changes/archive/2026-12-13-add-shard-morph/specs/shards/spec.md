## MODIFIED Requirements

### Requirement: Rendering again when a signal changes
When a signal passed to a shard changes in the browser, the browser SHALL
ask the server to render the shard with the current values of its signal
arguments and its plain arguments as placed, and SHALL update the content to
the response in place. Bindings in the new content SHALL work. Changes made
together SHALL cause one request. There SHALL be no other way to ask for a
render: a handler that wants one changes a signal passed to the shard.

#### Scenario: Search as you type
- **WHEN** a shard was given the signal `query` and the visitor types `go`
- **THEN** the server renders the shard with `query` holding `go` and the page shows the new results

#### Scenario: Refresh through a signal
- **WHEN** a handler adds an item through a procedure and then increments a `version` signal passed to the list's shard
- **THEN** the list is rendered again and shows the new item

### Requirement: Released bindings
When a shard's content is updated or replaced, every binding of the old
content SHALL stop, also the bindings of elements the update kept: their
expressions SHALL NOT run again and their handlers SHALL NOT fire. The
content SHALL then be bound anew from the new render's markers, so a kept
element has exactly the bindings its new markers declare, each once.

#### Scenario: Old content gone
- **WHEN** a shard was updated and a signal that its old content read changes
- **THEN** no expression of the old content is evaluated

#### Scenario: Kept button fires once
- **WHEN** a shard's button is kept by an update and the visitor clicks it
- **THEN** the handler of the new render runs once and the old handler does not run

#### Scenario: Marker removed from a kept element
- **WHEN** a kept element had a reactive attribute in the old render and none in the new one
- **THEN** that attribute no longer follows its signal

## ADDED Requirements

### Requirement: Shard content is updated in place
A shard rendered again SHALL change only what differs between its content
and the response. A node SHALL be kept when it matches: same node type, and
for an element the same tag and namespace, and for `input` the same `type`.
Children SHALL match by position unless they carry a key. Nodes without a
match SHALL be inserted from the response, and old nodes left without a
match SHALL be removed.

#### Scenario: Changed text only
- **WHEN** a shard renders again and only the text of one paragraph differs
- **THEN** every element of the content is the same element as before and the paragraph shows the new text

#### Scenario: Changed tag
- **WHEN** an element that was a `span` is a `strong` in the response
- **THEN** the `span` is removed and a `strong` from the response stands in its place

#### Scenario: Input type changed
- **WHEN** an `input` of type `text` is of type `number` in the response
- **THEN** a new `input` from the response replaces it

### Requirement: Elements never kept
Nothing SHALL run or load through a kept element that replacing the content
would not run or load. These elements SHALL never be kept: a `template`; a
`script`, in HTML or SVG; an `iframe` whose `sandbox`, `allow`,
`allowfullscreen`, `referrerpolicy`, `credentialless`, `src` or `srcdoc`
differs from the response's; an element that hosts a shadow root or whose
response declares one.

#### Scenario: Unstarted script
- **WHEN** a shard held a `script` with type `text/plain`, or an empty one, and the response renders it as JavaScript with text or with a `src`
- **THEN** the `script` from the response replaces it and nothing runs

#### Scenario: Tightened sandbox
- **WHEN** an `iframe` with `sandbox="allow-scripts allow-same-origin"` is rendered with `sandbox="allow-same-origin"` and another `srcdoc`
- **THEN** the `iframe` from the response replaces it and the new document's scripts do not run

#### Scenario: Shadow host
- **WHEN** a kept position holds an element with a shadow root
- **THEN** the element from the response replaces it

### Requirement: One node inserted or removed among unkeyed children
Where a child without a key is of another kind than the old child at its
place, that new child SHALL count as inserted when the old child matches the
next new child, and the old child SHALL count as removed when the old child
after it matches the new one; otherwise the new child SHALL replace the old.
Text nodes of white space only SHALL be stepped over in both comparisons, so
an element inserted or removed with the space templ writes between inline
siblings counts as one node.

#### Scenario: Message removed above a field
- **WHEN** an error paragraph stood above a focused field and the response renders the field without it
- **THEN** the paragraph is removed and the field is the same element, still focused

#### Scenario: Message inserted above a field
- **WHEN** the response renders an error paragraph above a field that had none above it
- **THEN** the paragraph is inserted and the field is the same element

#### Scenario: Hint inserted between spaced inline siblings
- **WHEN** a label, a space and a focused field are rendered as the label, a space, a hint, a space and the field
- **THEN** the hint and its space are inserted and the field is the same element, still focused

#### Scenario: Hint removed between spaced inline siblings
- **WHEN** a label, a space, a hint, a space and a focused field are rendered without the hint and its space
- **THEN** the field is the same element, still focused

### Requirement: Kept nodes take the response's attributes and text
A kept element's attributes, and a kept text's or comment's data, SHALL be
made equal to the response's, except the live state of form controls and the
`open` attribute that "Form controls keep their live state" and "Focus,
selection and scroll are kept" name. Attributes SHALL be compared and written
by namespace and local name.

#### Scenario: Attributes synced
- **WHEN** a kept element gains `disabled`, loses `title` and changes `class` in the response
- **THEN** it has `disabled`, no `title` and the response's `class`

#### Scenario: Text synced
- **WHEN** a kept paragraph's text differs in the response
- **THEN** the paragraph's text node holds the response's text

#### Scenario: Namespaced attribute
- **WHEN** a kept SVG element gains `xlink:href` in the response
- **THEN** it has `href` in the XLink namespace

### Requirement: The runtime's marks on kept elements
A mark the runtime set itself (the pending mark on the link being followed,
`aria-current` on a link to the page on screen) SHALL stay on a kept element
when the response lacks the attribute. When the response writes the
attribute, it SHALL be the application's, which the runtime never removes.

#### Scenario: Pending link kept
- **WHEN** a shard renders again during a navigation in place and keeps the link being followed
- **THEN** the link keeps its pending mark until the navigation ends

#### Scenario: Server writes aria-current
- **WHEN** the runtime had marked a kept link with `aria-current` and the response writes `aria-current="page"` on it
- **THEN** the attribute stays when the link no longer points at the page on screen

### Requirement: Keys match list items
An element's key SHALL be its `data-templstack-key` attribute, or its `id`
when it has none, compared among siblings only. An element with a key SHALL
match the old sibling with the same key, tag, namespace and `input` type,
wherever that sibling stands, and SHALL be moved where needed; an old element
with a key SHALL NOT match by position.

#### Scenario: Row added above the focused row
- **WHEN** a list's rows carry `data-templstack-key` and the response adds a row above the row whose field has focus
- **THEN** the focused row is the same element, its field keeps focus, caret and typed text, and the new row stands above it

#### Scenario: Reordered rows
- **WHEN** the response lists the rows with keys `b`, `a` where the page had `a`, `b`
- **THEN** both rows are the same elements as before, in the new order

#### Scenario: Same keys in two instances
- **WHEN** two instances of one shard render rows with the same keys
- **THEN** each instance matches its own rows

#### Scenario: No keys
- **WHEN** rows without keys gain a row at the top while the first row's unbound field holds typed text
- **THEN** the elements match by position, so the typed text stays in the first row's field, now showing the new row

### Requirement: Repeated keys
A key repeated among the old or the new children of one parent SHALL make
that parent's children match by position. In development it SHALL be
reported once in the console, without any value of the content.

#### Scenario: Repeated key
- **WHEN** a response has two sibling rows with the key `a`
- **THEN** the rows of that parent match by position and, in development, the console reports the repeated key once, naming the shard and not the key

### Requirement: Form controls keep their live state
An update SHALL NOT write the live state of a form control (`value`,
`checked`, `selected`, the selection). It SHALL write their default
attributes and a `textarea`'s text, so a control the visitor changed keeps
its live state and one the visitor did not change shows the new default. A
bound control SHALL follow its signal as its new binding does.

#### Scenario: Search field inside its results
- **WHEN** a text field bound to the shard's `query` argument sits inside that shard and the visitor types `gol` with the caret after `o` of `go|l` while the shard renders again
- **THEN** the field is the same element, keeps focus, holds the visitor's text, and the caret stays where it was

#### Scenario: Changed unbound field
- **WHEN** the visitor typed `milk` in an unbound field and the response renders it with `value=""`
- **THEN** the field still shows `milk`

#### Scenario: Untouched unbound field
- **WHEN** the visitor never changed an unbound field and the response renders it with `value="7"`
- **THEN** the field shows `7`

#### Scenario: Server resets a bound field
- **WHEN** the response renders a bound draft field empty for a scope signal the visitor did not change during the request
- **THEN** the signal and the field are empty

### Requirement: Focus, selection and scroll are kept
A kept element SHALL keep focus, caret, selection, composition and scroll
position. On a kept `details` or `dialog` element the `open` attribute SHALL
stay as it is, unless a reactive attribute binds it: then it SHALL follow its
signal, as after a replacement. When a kept element that had focus lost it during the update,
focus and its selection SHALL be put back without scrolling.

#### Scenario: Scrolled list
- **WHEN** a list inside a shard is scrolled and the shard renders again with one more item
- **THEN** the list keeps its scroll position

#### Scenario: Opened details
- **WHEN** the visitor opened a `details` element inside a shard that renders it closed
- **THEN** it stays open

#### Scenario: Bound open
- **WHEN** the visitor closed a `details` element whose `open` is bound to a signal that holds true, and the shard renders again
- **THEN** it is open, and it follows later changes of the signal

#### Scenario: Focus put back after a move
- **WHEN** the browser lacks an atomic move and a reorder moves the row whose field has focus
- **THEN** the field has focus and the same selection after the update

### Requirement: Fallback to replacement
When the update in place fails, the shard's content SHALL be replaced by the
response as a whole, bound as after any update, and the failure SHALL be
reported once in the console naming the shard.

#### Scenario: Update fails
- **WHEN** the update throws on a node it cannot handle
- **THEN** the content equals the response, its bindings work, and the console names the shard
