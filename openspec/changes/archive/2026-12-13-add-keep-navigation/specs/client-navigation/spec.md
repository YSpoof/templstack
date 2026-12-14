## ADDED Requirements

### Requirement: Kept elements across a navigation in place
When a navigation shows a destination in place, an element of the body on
screen marked with `Keep()` (the whole form) SHALL stay the same node, with
its subtree, when the destination has the matching element. The node SHALL
take the place of the destination's element, which SHALL be dropped without
ever being connected to the document.

#### Scenario: Player in the layout
- **WHEN** every page's layout renders `<audio id="radio" { Keep()... }>` and the visitor, while it plays, follows a link to another page shown in place
- **THEN** the audio element on the destination is the same node and is still playing

#### Scenario: Element at another place
- **WHEN** the page on screen has `<aside id="panel" { Keep()... }>` beside its content and the destination renders the same element below its content
- **THEN** the same node is shown below the destination's content, with the text the visitor typed in it

#### Scenario: Destination without the element
- **WHEN** the destination has no element with key `panel`
- **THEN** the panel is gone after the navigation, as without the attribute

#### Scenario: Destination drops the attribute
- **WHEN** the destination's element with key `panel` is not marked with `Keep()`
- **THEN** the destination's element is shown and the old one is gone

### Requirement: Which navigations keep elements
Keeping SHALL apply to every swap in place: links, back and forward,
`ui.Go`, `ui.Replace`, the redirect answers the framework follows in place
(against the final destination) and HTML error pages shown in place.

#### Scenario: Back and forward
- **WHEN** the visitor goes back in place to a page that carries the kept element
- **THEN** the kept element is the same node, with the state it has now rather than the state it had when that entry was left

#### Scenario: Redirect answer
- **WHEN** a procedure answers with a redirect to a page shown in place that carries the kept element
- **THEN** the kept element is the same node on that page

### Requirement: How a kept element is matched
A pair SHALL be made for a key (`data-templstack-key`, else `id`; an empty
key names nothing) only when each body has exactly one element with that key, both are outermost elements
marked with `Keep()` (not inside another such element), and
both have the same local name and namespace. Only the bodies SHALL be
searched.

#### Scenario: Other element name
- **WHEN** the page on screen has `<div id="w" { Keep()... }>` and the destination has `<section id="w" { Keep()... }>`
- **THEN** the destination's section is shown and the div is gone

#### Scenario: Empty key
- **WHEN** both bodies have `<div id="w" data-templstack-key="" { Keep()... }>`
- **THEN** nothing is kept and the destination's element is shown

#### Scenario: Nested kept elements
- **WHEN** a kept element with key `a` contains a kept element with key `b`, and the destination has a kept `a` too
- **THEN** `a` is kept with `b` inside it, and `b` is not matched on its own

### Requirement: Only marks with their render's token count
An element SHALL count as marked only when its `data-templstack-keep` was
verified: on the page on screen, against the page's token when it was bound;
on the destination, against the token the destination announces. A mark
without that token SHALL be ignored on either side, and reported in
development mode.

#### Scenario: Planted element on the page left
- **WHEN** the page on screen shows user HTML `<aside id="player" data-templstack-keep>` and not the site's player, and the destination renders the site's `<aside id="player" { Keep()... }>`
- **THEN** the destination's own player is shown and the planted element is gone with the old body

#### Scenario: Planted element on the destination
- **WHEN** the destination's element with the key of the kept panel carries a `data-templstack-keep` without the destination's token
- **THEN** the panel is not kept and the destination's element is shown

### Requirement: Keys that repeat keep nothing
Every element that carries a key SHALL count when deciding whether the key
repeats in a body, marked or not; a key that repeats in either body SHALL
keep nothing. `data-templstack-keep` on the `body` or `html` element SHALL
keep nothing.

#### Scenario: Key repeated by data
- **WHEN** the destination has the site's `<div id="chat" { Keep()... }>` and a comment in it also carries `id="chat"`
- **THEN** nothing is kept for `chat` and the destination's own element is shown

### Requirement: Kept elements move with moveBefore
The runtime SHALL move a kept element with `moveBefore` where the browser has
it, and with `insertBefore` within the same task where it does not. Either
way the node, its attributes, children, properties, listeners, the values of
its form controls and the playback of its media elements SHALL be kept.

#### Scenario: Frame with moveBefore
- **WHEN** a kept element holds an `iframe` whose input the visitor filled, in a browser with `moveBefore`, and the visitor follows a link in place to a page with the same kept element
- **THEN** the frame's document is the same, with the input's value

### Requirement: Kept elements in browsers without moveBefore
Where the browser lacks `moveBefore`, a frame inside a kept element reloads,
and focus, animations and open popovers inside it are reset, while the rest
is kept. In development mode the runtime SHALL report once per document a
kept element holding an `iframe`, `object` or `embed` that was moved without
`moveBefore`.

#### Scenario: Frame without moveBefore
- **WHEN** a kept element with a filled frame is carried to the next page in a browser without `moveBefore`, in development mode
- **THEN** the kept element and its other content are kept, the frame shows its document loaded anew, and the console says once that the frame reloaded because the browser has no `moveBefore`

### Requirement: Kept attributes across a navigation in place
When the destination's element with a key lists attribute names in
`Keep(...)`, and the body on screen has exactly one element with
that key, of the same name and namespace, marked with `Keep` and verified, each listed attribute SHALL take
that element's value, or be removed where it lacks it, before the
destination is bound. The list SHALL be the destination's.

#### Scenario: Menu stays open
- **WHEN** a script set `class="open"` on `<nav id="menu" class="closed" { Keep("class")... }>` and the visitor follows a link to a page with the same `nav`
- **THEN** the destination's menu has `class="open"`, shows the destination's links and is bound as usual

#### Scenario: Unmarked element on the page left
- **WHEN** the page on screen's element with the key `menu` is not marked with `Keep` (or carries a `data-templstack-keep` without its page's token)
- **THEN** the destination's menu keeps its own attributes

### Requirement: Names the list form keeps across a navigation
Only the names the list form keeps in a shard SHALL be copied across a
navigation: `class`, `hidden`, `open`, `aria-*` but `aria-current`, `data-*`
but every name starting with `data-ts` or `data-templstack`. Any other listed name SHALL be
ignored.

#### Scenario: A name the list form does not keep
- **WHEN** the destination's element lists `class href` and the page on screen's element has another `href`
- **THEN** the destination's element takes the class from the page on screen and keeps its own `href`

### Requirement: Nothing inside a kept element is bound after a navigation
After a navigation in place the runtime SHALL bind no marker on or inside a
moved kept element, SHALL mark no link inside it as current and SHALL not
watch a link inside it for a visible prefetch; triggers, element references
and shards inside it SHALL do nothing. A link inside it SHALL still be
followed in place, and the pending mark set on it SHALL be removed when the
navigation ends.

#### Scenario: Procedure button inside a kept element
- **WHEN** a kept element contains a button with an event handler that calls a procedure, and the visitor navigates in place to a page with the same kept element
- **THEN** a click on the button calls nothing, and in development mode the console has said that bindings inside a kept element are not bound

### Requirement: Navigations that keep nothing
Nothing SHALL be kept when the destination loads as a document: another head
digest or build, a destination that is not a page, a download, an HTTP
redirect, a network failure, or a refused redirect destination. A reload
SHALL keep nothing. A navigation superseded before its swap SHALL move
nothing.

#### Scenario: Destination with another head
- **WHEN** the visitor follows a link to a page whose head digest differs, while a kept player plays
- **THEN** the destination loads as a document and the player is gone with the old document

#### Scenario: Two quick clicks
- **WHEN** the visitor follows a link and, before it is shown, a second link to a page with the same kept element
- **THEN** the kept element is moved once, into the second destination

### Requirement: Focus and scroll with kept elements
After a navigation in place no element inside a kept element SHALL keep
focus, under both drivers: focus SHALL be reset as for any navigation (by the
browser under the Navigation API; under the History driver the runtime blurs
a focused element inside a kept element). The
page's scroll rules SHALL not change. The kept element's own `scrollTop` and
`scrollLeft` SHALL be the values it had before the navigation.

#### Scenario: Focused field in a kept panel
- **WHEN** a field inside a kept element has focus and a `ui.Go` shows another page with the same kept element in place
- **THEN** the field keeps its value but not focus, with and without the Navigation API

#### Scenario: Scrolled list
- **WHEN** a kept element that is a scroll container was scrolled to 300 pixels and the visitor follows a link in place to a page with the same kept element
- **THEN** its `scrollTop` is 300 after the navigation, in browsers with and without `moveBefore`

### Requirement: A failed move does not break the page
Matching, list copies and placeholders SHALL be done in the parsed
destination before the page on screen changes. A kept element whose move
fails SHALL be left out, and the destination's own element SHALL be shown at
its place; when that fails too, the place SHALL stay empty. No placeholder
SHALL stay, the other kept elements SHALL still be carried, and the
destination SHALL be bound. The old body SHALL be removed whatever fails
after the new body was inserted.

#### Scenario: Move throws
- **WHEN** moving a kept element throws during the swap
- **THEN** the destination is shown with its own element at that place, the document has one body, and the destination is bound

#### Scenario: Move and fallback throw
- **WHEN** moving one kept element throws and showing the destination's own element there throws too
- **THEN** that place is empty, the other kept elements are carried, and the destination is bound

### Requirement: Refused keeping is reported in development
In development mode the runtime SHALL report with `console.error`, once per
navigation for each reason and naming the key where there is one: a kept
element without a key or with an empty one, a key that repeats in either
body, a pair of different element names or namespaces, the attribute on
`body` or `html`, and a name the destination's list holds that the list form
does not keep. In production these SHALL be silent.

#### Scenario: Kept element without a key
- **WHEN** a page in development mode has `<div { Keep()... }>` without `id` or `data-templstack-key` and the visitor navigates in place
- **THEN** the console says that a kept element without a key is not kept, and the destination's content is shown
