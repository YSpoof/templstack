## MODIFIED Requirements

### Requirement: View transitions are opted in
A navigation in place SHALL run inside a view transition only when the page
being left asks for it with `data-templstack-transition`, any value but
`off`: on the link or form that started it or an ancestor, the `html` element
included, or, for a navigation without one (back, forward, `ui.Go`,
`ui.Replace`, `ui.Back`, a redirect), on the `html` element. `off` on the
element or any ancestor SHALL win. The attributes are read when the page is
swapped: a link or form no longer in the document by then SHALL count with
the attributes left on it and above it, and the `html` element SHALL decide
the rest, as for a navigation without one. For a link or form in a shadow
tree the attributes above its host SHALL count as its ancestors' do.

A link or a GET form that changes a render key of the page on screen
(requirement "Render keys" of `url-state`) is such a navigation, so the
attribute on `html` animates it. The render after a write of a render key, a
`Set` of its signal or a field bound to it (requirement "A write of a render
key renders the page again" of `url-state`), and the swap of
`ui.RefreshPage()` SHALL run without a view transition. A redirect answer is
no such render: that of a refresh, and that of a write's render when it leads
to another path, goes to its destination as a navigation, animated as any
other.

#### Scenario: Whole page
- **WHEN** the page has `<html data-templstack-transition>` and the visitor follows a link to a listed page in a browser with view transitions
- **THEN** the swap runs inside a view transition

#### Scenario: Without the attribute
- **WHEN** no element carries the attribute
- **THEN** no view transition is started

#### Scenario: Turned off on a link
- **WHEN** the `html` element carries the attribute and the link carries `data-templstack-transition="off"`
- **THEN** that navigation starts no view transition

#### Scenario: A link its handler took out of the document
- **WHEN** the `html` element carries the attribute and the link followed stands in no document when the page is swapped
- **THEN** the swap runs inside a view transition

#### Scenario: A removed link that says off, or an html that does
- **WHEN** the link followed stands in no document and carries `data-templstack-transition="off"`, or the `html` element does
- **THEN** that navigation starts no view transition

#### Scenario: A removed link that asks for one
- **WHEN** the link followed stands in no document and carries the attribute, and the `html` element carries none
- **THEN** the swap runs inside a view transition


#### Scenario: Off around a shadow host
- **WHEN** the `html` element carries the attribute, the link followed stands in a shadow tree, and an element around its host carries `data-templstack-transition="off"`
- **THEN** that navigation starts no view transition

#### Scenario: A link in a shadow tree under a marked html
- **WHEN** the `html` element carries the attribute and the link followed stands in a shadow tree with no `off` on it, its host or their ancestors
- **THEN** the swap runs inside a view transition

### Requirement: When no view transition starts
The swap SHALL run without a view transition when the browser lacks the API,
the visitor prefers reduced motion, the document is hidden, the browser
already animated the traversal, the navigation keeps the page on screen, or
it loads a document. It SHALL also run without one when the navigation ends
on the path of the page on screen (it would carry the type `same`) and the
element followed or an ancestor, the `html` element included, carries
`data-templstack-transition="paths"` (any case, outer spaces ignored): the
page is swapped at once, and `document.startViewTransition` is not called.
`paths` SHALL turn the transition on for any other navigation as any value
but `off` does, and around a shard it is a value as any other.

#### Scenario: Browser without the API
- **WHEN** a page that opted in runs in a browser without `document.startViewTransition`
- **THEN** the navigation shows the destination as without the attribute

#### Scenario: Reduced motion
- **WHEN** the visitor prefers reduced motion
- **THEN** no view transition is started

#### Scenario: Paths on html, a pager
- **WHEN** the page has `<html data-templstack-transition="paths">` and the visitor follows a link to another address of the path on screen, or goes back to one
- **THEN** the page is swapped without `document.startViewTransition`

#### Scenario: Paths on html, another path
- **WHEN** the page has `<html data-templstack-transition="paths">` and the visitor follows a link to a page of another path
- **THEN** the swap runs inside a view transition of the type `forward`

#### Scenario: Paths around a shard
- **WHEN** an element around a shard carries `data-templstack-transition="paths"` and the shard's content changes
- **THEN** the update runs inside a view transition of the type `shard`

