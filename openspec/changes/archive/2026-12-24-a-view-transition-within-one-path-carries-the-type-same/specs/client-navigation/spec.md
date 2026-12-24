## MODIFIED Requirements

### Requirement: View transitions are opted in
A navigation in place SHALL run inside a view transition only when the page
being left asks for it with `data-templstack-transition`, any value but
`off`: on the link or form that started it or an ancestor, the `html` element
included, or, for a navigation without one (back, forward, `ui.Go`,
`ui.Replace`, `ui.Back`, a redirect), on the `html` element. `off` on the
element or any ancestor SHALL win.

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

### Requirement: Transition types
A view transition of a navigation SHALL carry the type `back` for a back
traversal (`ui.Back` included) and `forward` for any other navigation, under
both drivers, where the browser supports types.

A view transition of a navigation that finally shows the path of the page on
screen SHALL carry the type `same` beside `forward` or `back`, under both
drivers: by a link, a GET form, `ui.Go`, back, forward or a redirect, where
the path finally shown counts. Paths SHALL be compared by their segments
percent-decoded, a final slash left out; the query and the fragment do not
count. A `%2F` inside a segment is no separator, letters keep their case, and
a segment whose escapes do not decode compares as written. A navigation to another path SHALL carry `forward` or `back` alone,
and a shard's transition SHALL never carry `same`. `same` SHALL NOT change
whether a transition runs: "View transitions are opted in" decides, and a
browser without types runs the transition untyped.

#### Scenario: Back
- **WHEN** a visitor goes back to a page shown in place on a page that opted in
- **THEN** `:active-view-transition-type(back)` matches during the transition, with and without the Navigation API

#### Scenario: A link to the path on screen
- **WHEN** a page at `/a` that opted in follows a link to `/a?page=2`, then one to `/b`, then one to `/b?page=2#x`, under both drivers
- **THEN** the types are `forward` and `same`, then `forward` alone, then `forward` and `same`

#### Scenario: A GET form
- **WHEN** a visitor on `/a` submits a GET form with a field to `/a`, then one to `/c`, under both drivers
- **THEN** the types are `forward` and `same`, then `forward` alone

#### Scenario: Back and forward
- **WHEN** a visitor on `/a` follows a link to `/a?page=2`, goes back and forward, follows a link to `/b`, and goes back and forward, under both drivers
- **THEN** the back within `/a` is typed `back` and `same` and the forward within it `forward` and `same`, while the back and forward between `/a` and `/b` are typed `back` and `forward` alone

#### Scenario: The path finally shown
- **WHEN** a visitor on `/a` runs `ui.Go("/a?page=2")`, follows a link to `/save`, whose answer redirects to `/a?saved=1`, then a link to `/b`, whose answer redirects to `/c`, under both drivers
- **THEN** the first two transitions are typed `forward` and `same`, and the third `forward` alone

#### Scenario: A final slash and another escaping
- **WHEN** a visitor on `/a` follows links to `/a/?page=2`, `/a?page=3`, `/x@` and `/x%40?page=2`, under both drivers
- **THEN** only the transition to `/x@` lacks `same`

#### Scenario: A style for the path shown
- **WHEN** a page that opted in, in Chrome, follows a link to another query of its path and goes back, with and without the Navigation API, and, with it, under a content security policy without a nonce, with and without Trusted Types
- **THEN** a same-origin stylesheet's rule under `:active-view-transition-type(same)` applies during both transitions, and during neither a navigation to another path nor the back from it

#### Scenario: A shard
- **WHEN** a shard that opted in renders again
- **THEN** its transition's one type is `shard`

#### Scenario: A browser without types
- **WHEN** a transition that would carry `forward` and `same` starts in a browser that takes the update function alone
- **THEN** the transition runs untyped

#### Scenario: A held navigation superseded
- **WHEN** a visitor on `/a` follows a link to `/b` and, while its transition's update waits, runs `ui.Go("/a?x=1")`, under both drivers
- **THEN** the second transition is typed `forward` and `same`, compared with `/a`, still on screen

#### Scenario: A traversal of two entries
- **WHEN** a visitor on `/a` follows links to `/b` then `/a?page=2`, goes back two entries and forward two, under both drivers
- **THEN** the two are typed `back` and `same` and `forward` and `same`; after links to `/a?page=2` then `/b` instead, `back` and `forward` alone

#### Scenario: Paths that only look alike
- **WHEN** a visitor follows links from `/x/y` to `/x%2Fy`, from `/x%2Fy` to `/x/y`, from `/m%zz` to `/m%FF`, from `/` to `/a` and from `/a` to `/A`, under both drivers
- **THEN** each transition is typed `forward` alone

#### Scenario: One path under another query
- **WHEN** a visitor follows links from `/x%2Fy` to `/x%2Fy?page=2`, from `/m%zz` to `/m%zz?page=2`, from `/m%FF` to `/m%FF?page=2` and from `/` to `/?q=x`, under both drivers
- **THEN** each transition is typed `forward` and `same`

#### Scenario: A fragment of the document loaded
- **WHEN** a document loaded at `/a#top` first navigates, by a link to `/a?page=2` or to `/b`, under both drivers
- **THEN** the transition to `/a?page=2` is typed `forward` and `same`, the one to `/b` `forward` alone

