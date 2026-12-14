## ADDED Requirements

### Requirement: Link mark during a navigation
When a link is followed in place, the runtime SHALL set the attribute
`data-templstack-pending` with an empty value on that `a` or `area` element at
once, and SHALL keep it until the destination is shown or the navigation
fails, is replaced by a newer one, or turns into a document load.

#### Scenario: Slow destination
- **WHEN** a visitor clicks a link to a listed page that answers after one second
- **THEN** the link carries `data-templstack-pending` from the click until the destination is shown

#### Scenario: Second click
- **WHEN** a visitor clicks one link to a listed page and, before it is shown, another
- **THEN** the first link no longer carries the mark and the second one does

### Requirement: Document mark during a navigation
While a navigation in place is under way, the runtime SHALL set
`data-templstack-pending` with an empty value on the `html` element, but only
once the navigation has lasted 200 ms. Back and forward shown in place SHALL
count as navigations; prefetches and moves between entries of the page on
screen SHALL NOT.

#### Scenario: Slow navigation
- **WHEN** a navigation in place lasts one second
- **THEN** the `html` element carries the mark from 200 ms until the destination is shown

#### Scenario: Fast navigation
- **WHEN** a navigation in place ends after 50 ms
- **THEN** the `html` element never carried the mark

#### Scenario: Back shown in place
- **WHEN** a visitor goes back to a page of the application that takes one second to fetch
- **THEN** the `html` element carries the mark after 200 ms and no link carries one

#### Scenario: Hover prefetch
- **WHEN** a destination is fetched ahead on hover
- **THEN** no mark is set

### Requirement: Marks are removed when a navigation ends
The runtime SHALL remove its pending marks after the destination is shown and
before `templstack:navigate` fires, before it starts a document load for any
reason, when the visitor stops a navigation, and when a page is restored from
the back-forward cache. A newer navigation SHALL keep the document's timer or
mark.

#### Scenario: Shown in place
- **WHEN** the destination is shown and `templstack:navigate` fires
- **THEN** the listener finds no `data-templstack-pending` on the `html` element

#### Scenario: Fallback to a document load
- **WHEN** a link to a listed page answers with a file download
- **THEN** both marks are removed before the browser loads the destination

#### Scenario: Return from the back-forward cache
- **WHEN** a navigation fell back to a document load and the visitor goes back to the page restored from the back-forward cache
- **THEN** neither the link nor the `html` element carries the mark

### Requirement: Links to the page on screen
The runtime SHALL set `aria-current="page"` on every link of the page that the
rule "Which links are current" accepts: on the loaded page, on a page shown in
place, on a shard's new content, and on a link whose `href` a reactive
attribute changed. A link that stops being current SHALL lose the mark the
runtime set. A document in which the runtime binds nothing SHALL get no mark.

#### Scenario: Navigation bar after a navigation
- **WHEN** the page `/about` has links to `/` and `/about` and a visitor navigates in place to `/`
- **THEN** on the new page the link to `/` carries `aria-current="page"` and the link to `/about` does not

#### Scenario: Shard content
- **WHEN** a shard rendered again holds a link to the page on screen
- **THEN** that link carries `aria-current="page"`

#### Scenario: Reactive href
- **WHEN** a reactive `href` of a link the runtime marked changes to another page
- **THEN** the link no longer carries `aria-current`

### Requirement: Which links are current
A link SHALL be current when it is an `a` or `area` with `href`, of the
page's origin and of scheme `http` or `https`, with no `#` in its URL, and
its path, compared segment by segment with each segment percent-decoded, is
the path on screen (exact) or a prefix of it (prefix). The query SHALL be
ignored. The table `browser/testdata/current.json` SHALL pin the rule.

#### Scenario: Exact
- **WHEN** the page on screen is `/posts?page=2` and a link points to `/posts`
- **THEN** the link is current

#### Scenario: Fragment
- **WHEN** the page on screen is `/about` and a link points to `/about#team`
- **THEN** the link is not current

#### Scenario: Prefix by segments
- **WHEN** the page on screen is `/posts/7` and links to `/posts` and `/post` ask for prefix matching
- **THEN** the link to `/posts` is current and the link to `/post` is not

#### Scenario: Encoded path
- **WHEN** the page on screen is `/caf%C3%A9` and a link points to `/café`
- **THEN** the link is current

### Requirement: Choosing how links match
The nearest `data-templstack-current` among a link and its ancestors SHALL
decide: `exact` or no attribute for exact matching, `prefix` for prefix
matching, `off` for no mark. `off` on the link or any ancestor SHALL win over
any value below it, and any other value SHALL count as `off`.

#### Scenario: Section link
- **WHEN** `<nav data-templstack-current="prefix">` holds a link to `/posts` and the page on screen is `/posts/7`
- **THEN** the link carries `aria-current="page"`

#### Scenario: Turned off above
- **WHEN** `<footer data-templstack-current="off">` holds a link with `data-templstack-current="prefix"` to the page on screen
- **THEN** the link carries no mark

#### Scenario: Unknown value
- **WHEN** a link to the page on screen carries `data-templstack-current="yes"`
- **THEN** the link carries no mark

### Requirement: The application's attributes are left alone
The runtime SHALL NOT set, change or remove `aria-current` or
`data-templstack-pending` on an element that carried the attribute before the
runtime set it, and SHALL remove only marks it set itself while they still
hold the value it wrote.

#### Scenario: Server-rendered aria-current
- **WHEN** the application renders `<a href="/" aria-current="step">` on `/`
- **THEN** the attribute stays `step`

#### Scenario: Application's pending attribute
- **WHEN** the application renders `data-templstack-pending` on a link and the visitor follows another link in place
- **THEN** the first link keeps its attribute after the navigation ends

#### Scenario: Value changed by the application
- **WHEN** the application sets `aria-current="false"` on a link the runtime marked, and the link stops being current
- **THEN** the attribute stays `false`

### Requirement: Marks belong to the browser
The server SHALL write none of the marks, so the HTML and the head digest of a
page SHALL be the same as without them. The runtime SHALL write them only on
the `html` element and on links. Without JavaScript nothing SHALL be marked.
Both drivers SHALL set and remove them alike.

#### Scenario: Without JavaScript
- **WHEN** a page is loaded with JavaScript disabled
- **THEN** no element carries `data-templstack-pending` or an `aria-current` the application did not write

#### Scenario: Both drivers
- **WHEN** the same slow navigation, fast navigation, fallback and back step run under the Navigation API driver and the History driver
- **THEN** the marks appear and disappear at the same points under both

## MODIFIED Requirements

### Requirement: Attributes of the html element
A navigation SHALL copy the attributes of the destination's `html` element to
the current one and remove those the destination lacks, except attributes
starting with `data-ts-` and the runtime's own marks, `data-templstack` and
`data-templstack-pending`, which SHALL be neither copied nor removed. Bindings
on the `html` element SHALL NOT be supported.

#### Scenario: Language attribute
- **WHEN** a visitor navigates in place from a page with `<html lang="en">` to one with `<html lang="pt">`
- **THEN** the `html` element has `lang="pt"`

#### Scenario: Binding marker on the html element
- **WHEN** the destination's `html` element carries an attribute starting with `data-ts-`
- **THEN** that attribute is not copied to the current `html` element

#### Scenario: Pending mark during the swap
- **WHEN** a slow navigation set `data-templstack-pending` on the `html` element and the destination's `html` element lacks it
- **THEN** the swap leaves it, and the runtime removes it once the destination is shown
