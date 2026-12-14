## ADDED Requirements

### Requirement: Leave guard on document unloads
While at least one leave guard of the page on screen is true, a document
unload (leaving the site, a reload, closing the tab, a link that loads a
document) SHALL be met with the browser's own confirmation through
`beforeunload`. While no guard is true, the runtime SHALL have no
`beforeunload` listener on the window.

#### Scenario: Leaving the site with unsaved input
- **WHEN** a guard's condition is true and the visitor follows a link to another origin
- **THEN** the browser asks whether to leave, and the page stays when the visitor says no

#### Scenario: No guard true
- **WHEN** every guard's condition is false
- **THEN** the window has no `beforeunload` listener of the runtime

### Requirement: Leave guard on navigations in place
While at least one leave guard is true, a navigation that would show another
page in place, started by a link, a GET form, `ui.Go` or `ui.Replace`, SHALL
first ask with `window.confirm` and the message of the first true guard in
document order, before anything is fetched or the address changes. When the
visitor refuses, the page, the address and the history SHALL stay as they
were. The condition SHALL be read when the navigation starts, so a handler
that clears it before `ui.Go` is not asked.

#### Scenario: Refused
- **WHEN** a guard with the message `Discard your changes?` is true and the visitor clicks a link to a listed page and refuses
- **THEN** nothing is requested, the address and the history are unchanged, and the page keeps its input

#### Scenario: Accepted
- **WHEN** the visitor accepts instead
- **THEN** the destination is shown in place and no second confirmation appears

#### Scenario: Cleared before going
- **WHEN** a handler runs `dirty.Set(false)` and then `ui.Go("/posts")` while the guard reads `dirty`
- **THEN** no confirmation appears

#### Scenario: Two guards
- **WHEN** two guards are true with the messages `A` and `B`, `A` first in the document
- **THEN** one confirmation with `A` appears

### Requirement: Leave guard on back and forward
While a guard is true, a back or forward that would show another page in
place, `ui.Back` included, SHALL be asked as a navigation in place where the
browser lets the runtime cancel it: under the Navigation API when the
`navigate` event is cancelable. Where it cannot be cancelled (under the
History API, where the address has already changed, or when the browser made
the event not cancelable) the runtime SHALL NOT ask and the traversal SHALL
go through.

#### Scenario: Back with the Navigation API
- **WHEN** a guard is true, the browser offers a cancelable `navigate` event for a back to a page shown in place, and the visitor refuses
- **THEN** the page and the address stay

#### Scenario: Back without the Navigation API
- **WHEN** a guard is true in a browser without `window.navigation` and the visitor goes back to a page shown in place
- **THEN** no confirmation appears and the earlier page is shown

### Requirement: What the leave guard never asks
The runtime SHALL NOT ask for a redirect of a procedure, a shard or a form
post, also when it loads a document, nor for a document load it starts
because the address already changed. After the visitor accepted a navigation,
its fallback to a document load SHALL NOT ask again. A navigation that keeps
the page on screen (a fragment link) SHALL NOT be asked.

#### Scenario: Procedure redirect
- **WHEN** a guard is true and a procedure call answers with a redirect
- **THEN** the destination is shown without any confirmation

#### Scenario: Shard redirect to a document
- **WHEN** a guard is true and a shard answers with a redirect to a path that is not a page
- **THEN** the destination loads as a document without the browser asking

#### Scenario: Accepted navigation falls back
- **WHEN** the visitor accepted a navigation whose destination answers with a file
- **THEN** the document loads without the browser asking again

### Requirement: Replacing links
A link or GET form followed in place that carries `data-templstack-replace`,
or has an ancestor that carries it, with any value, SHALL replace the current
history entry instead of adding one; when it falls back to a document load,
that load SHALL replace the entry too. No value SHALL turn it off again below.

#### Scenario: Tab bar
- **WHEN** a visitor on `/a` clicks a link to the listed page `/b` inside `<nav data-templstack-replace>` and then goes back
- **THEN** the page visited before `/a` is shown

### Requirement: Links that keep the scroll position
A link or GET form followed in place that carries `data-templstack-noscroll`,
or has an ancestor that carries it, with any value, SHALL show the
destination at the current scroll position instead of the top or its
fragment. Going back to the entry it left SHALL restore that entry's own
position.

#### Scenario: Pager
- **WHEN** the visitor has scrolled 600 pixels down and clicks `<a href="/posts?page=2" data-templstack-noscroll>`
- **THEN** the destination is shown 600 pixels down, as far as its height allows

### Requirement: GET forms followed in place
A GET form submission that "Forms left to the browser" does not exclude, and
whose action URL a link would be followed in place to, SHALL be followed in
place to the action URL with its query replaced by the form's fields
(`application/x-www-form-urlencoded`, a file as its name, the fragment kept).
It SHALL add an entry, or replace the current one for the current URL.

#### Scenario: Search box
- **WHEN** a visitor submits `<form action="/search"><input name="q" value="a b"></form>` and `/search` is a listed page
- **THEN** `/search?q=a+b` is shown in place and the address is `/search?q=a+b`

#### Scenario: Submitter's own action
- **WHEN** the form is submitted with `<button formaction="/find">` and `/find` is a listed page
- **THEN** `/find?q=a+b` is shown in place

### Requirement: Who cancels a GET form or a replacing link
A GET form submission or a click on a link with `data-templstack-replace`
SHALL be taken in place only after the handlers of the element, its
ancestors and the document have run, and SHALL be left alone when one of
them cancelled it. A cancel by a window-level listener registered after the
runtime SHALL NOT be required to be seen.

#### Scenario: Handler cancels the search
- **WHEN** a document-level submit handler the page registered after the runtime calls `preventDefault()` on the search form's submission
- **THEN** nothing is requested and the address stays

### Requirement: Pending mark on GET forms
While a GET form submission followed in place is under way, the form element
SHALL carry `data-templstack-pending` as a followed link does, never changing
a value the application wrote.

#### Scenario: Pending form
- **WHEN** the search form is submitted and the destination has not answered yet
- **THEN** the form carries `data-templstack-pending`, and loses it once `/search?q=a+b` is shown

### Requirement: Forms left to the browser
A form submission SHALL be left to the browser when its method is POST or
`dialog`, its target is another browsing context, it or an ancestor carries
`data-templstack-reload`, the submit event was cancelled or dispatched by a
script (not trusted), or its action is not
a listed page of this origin.

#### Scenario: Post form
- **WHEN** a visitor submits `<form method="post" action="/search">` without the runtime's form marker
- **THEN** the browser submits it as a document

#### Scenario: Excluded form
- **WHEN** a GET form to a listed page sits inside `<div data-templstack-reload>`
- **THEN** the browser loads the result as a document

## MODIFIED Requirements

### Requirement: History and scroll
Back and forward SHALL show the earlier page in place. A new navigation that
shows a page in place SHALL scroll to the top, or to the element named by the
URL's fragment, unless the link or form asks to keep the scroll position with
`data-templstack-noscroll`. Going back or forward SHALL restore the scroll
position the page had when it was left.

#### Scenario: Back
- **WHEN** a visitor follows a link to a listed page and then goes back
- **THEN** the first page is shown again without a document load, at its earlier scroll position

#### Scenario: Kept position
- **WHEN** a visitor scrolled down follows a link to a listed page that carries `data-templstack-noscroll`
- **THEN** the destination is shown at the same scroll position

### Requirement: Ordinary browser behavior is kept
A click SHALL be left to the browser when a modifier key is held, when it is
not the primary button, when the link has a `download` attribute, a `target`
other than `_self` or a `rel` containing `external`, when the event was
already cancelled, when the URL has another origin or scheme, or when it
differs from the current one only in its fragment. Navigations not started
by a link or a GET form, such as those of scripts, SHALL stay with the
browser.

#### Scenario: Open in a new tab
- **WHEN** a visitor clicks a link to a listed page with the control key held
- **THEN** the runtime does nothing and the browser opens a new tab

#### Scenario: External relation
- **WHEN** a visitor clicks `<a href="/about" rel="external">`
- **THEN** the destination loads as a document

#### Scenario: Navigation by a script
- **WHEN** a script sets `location.href` to a listed page
- **THEN** the browser loads it as a document
