## ADDED Requirements

### Requirement: A destination that declares a shadow root loads as a document
When what a navigation in place would place declares a shadow root
(`<template shadowrootmode>`), in its body or in its page region when that
alone is placed, the destination SHALL load as a document: only a document's
own parser attaches one. This SHALL hold whether the server or the page's view
rendered the destination, and for a page refresh. A view whose render declares
one SHALL fail as one that did not render, and the server's navigation of the
same address SHALL load the document. A shadow root declared in layouts that
stay on screen SHALL change nothing. An `ssr=false` page, a load of which shows
the browser's render and no other, SHALL be exempt: its boot, its view and the
server's whole page SHALL show it.

#### Scenario: In the page region
- **WHEN** a link's destination declares a shadow root in its page region
- **THEN** the destination loads as a document and nothing is swapped (`browser/test/navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in its page region: loads as a document`)

#### Scenario: In layouts that replace those on screen
- **WHEN** the destination has another frame and its layouts declare a shadow root
- **THEN** the destination loads as a document (`navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in layouts that replace those on screen: loads as a document`)

#### Scenario: In the layouts that stay
- **WHEN** the layouts on screen declare a shadow root and a link leads to a page of the same frame
- **THEN** the page region is shown in place (`navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in the layouts that stay: is shown in place`)

#### Scenario: A view's render
- **WHEN** the view of a link's destination renders a shadow root, and so does the server's page
- **THEN** the server's navigation of the address is made once and the destination loads as a document (`browser/test/navigate.viewFallback.test.mjs`: `a view whose render declares a shadow root: the server navigation, which loads the document, once`)

#### Scenario: An ssr=false page
- **WHEN** an `ssr=false` page whose view declares a shadow root is loaded and a link then leads to another such page
- **THEN** the boot shows the first and the view shows the second, with no document load (`browser/test/bootView.shadow.test.mjs`: `an ssr=false page whose view declares a shadow root is shown by its boot, and by a link to it`)

#### Scenario: The server's whole page of an ssr=false page
- **WHEN** a link to an `ssr=false` page is answered by the server's whole page, which declares a shadow root
- **THEN** the page is shown in place (`bootView.shadow.test.mjs`: `the server's whole page of an ssr=false page that declares a shadow root is shown in place too`)

### Requirement: A document load the runtime starts asks every leave guard
While a leave guard is true, a `ui.Go` or `ui.Replace` that loads a document
SHALL first ask with `window.confirm`, asking every guard, the layouts'
included. That SHALL hold whatever the address, also for the address on screen
without its fragment on a page with URL state, where nothing but the fragment
differs. A redirect SHALL NOT be asked, and a move to a fragment of the page on
screen loads nothing and SHALL NOT be asked.

#### Scenario: The fragment dropped on a page with URL state
- **WHEN** a guard is true on `/form#x`, a page with URL state, a handler goes to `/form` and the visitor refuses, under both drivers
- **THEN** the guard asked once and nothing loads (`browser/test/navigate.guard.test.mjs`: `history: go from a fragment to the same URL without it asks on a page with URL state too`, and `api: ...`)

#### Scenario: A layout's guard before the go's document load
- **WHEN** a guard of a layout is true on `/a#x`, a handler goes to `/a` and the visitor refuses
- **THEN** the layout's question was asked and nothing loads (`browser/test/navigate.regionBounds.test.mjs`: `go from a fragment to the same URL without it asks the layout's guard before the document load`)

### Requirement: A navigation that never began leaves the next one asked
When the visitor accepted a leave guard's question for a `ui.Go` or
`ui.Replace` whose navigation a `navigate` listener of the page cancelled
before the runtime began it, or for a back or forward to an entry that loads a
document which such a listener cancelled after the runtime's, the next
navigation SHALL be asked again, also when the listener that cancelled wrote
the history itself. A navigation in place under way SHALL keep the answer.

#### Scenario: A go the page cancels
- **WHEN** a guard is true, a handler's `ui.Go` is accepted and a listener of the page cancels its navigation, and the visitor then follows a link
- **THEN** the guard asks again (`browser/test/navigate.guard.test.mjs`: `api: after a go whose navigation the page cancelled, the next navigation is asked`)

#### Scenario: An accepted back the page cancels
- **WHEN** a guard is true, the visitor accepts a back to an entry that loads a document, a later listener cancels it, and the visitor follows a link
- **THEN** the guard asks again (`navigate.guard.test.mjs`: `api: after an accepted back to an unknown entry that the page cancelled, the next navigation is asked`)

#### Scenario: A back cancelled and answered with a history write
- **WHEN** the listener that cancels the accepted back also calls `history.replaceState`, and the visitor follows a link
- **THEN** the guard asks again (`navigate.guard.test.mjs`: `api: after an accepted back that the page cancelled and answered with replaceState, the next navigation is asked`)

## MODIFIED Requirements

### Requirement: Leave guard on back and forward
While a guard is true, a back or forward that the driver shows or loads,
`ui.Back` included, SHALL ask every true leave guard, the layouts' too, before
anything is fetched or loaded, where the browser lets the runtime cancel it:
under the Navigation API when the `navigate` event is cancelable. That holds
for one shown in place, for one to an entry the driver does not know, which
loads as a document, and, from a page that showed a flash, for one to a
fragment of the address on screen, which replaces the page. Where it cannot be
cancelled (under the History API, where the address has already changed, or
when the browser made the event not cancelable) the runtime SHALL NOT ask and
the traversal SHALL go through.

#### Scenario: Back with the Navigation API
- **WHEN** a guard is true, the browser offers a cancelable `navigate` event for a back to a page shown in place, and the visitor refuses
- **THEN** the page and the address stay

#### Scenario: Back without the Navigation API
- **WHEN** a guard is true in a browser without `window.navigation` and the visitor goes back to a page shown in place
- **THEN** no confirmation appears and the earlier page is shown

#### Scenario: An unknown entry of the page's URL state
- **WHEN** a guard is true, a cancelable back leads to an entry the driver does not know whose address differs in a URL-state key alone, and the visitor refuses
- **THEN** the guard asked, the navigation is cancelled and nothing loads (`browser/test/navigate.guard.test.mjs`: `api: a back to an unknown entry of the page's URL state loads a document: asked when cancelable`)

#### Scenario: A fragment's entry from a flashed page
- **WHEN** the page on screen showed a flash, a layout's guard is true, a cancelable forward leads to an entry of a fragment of its address, known to the driver or not, and the visitor refuses
- **THEN** the guard asked once, nothing is fetched or loaded and the flash stays (`browser/test/navigate.flashed.test.mjs`: `api: from a flashed page a cancelable forward to the entry of a fragment asks the leave guard; kept, nothing is fetched or loaded`, and the same to `an unknown entry of a fragment`)

### Requirement: What the leave guard never asks
The runtime SHALL NOT ask for a redirect of a procedure, a shard or a form
post, also when it loads a document, nor for a document load it starts
because the address already changed. After the visitor accepted a navigation,
its fallback to a document load SHALL NOT ask again. A navigation that keeps
the page on screen (a link or `ui.Go` to a fragment of it, or a back or forward
within it) SHALL NOT be asked; one to the same URL without its fragment loads a
document and SHALL be. A back or forward from a page that showed a flash
replaces the page, also one to a fragment of its address, and is asked ("Leave
guard on back and forward").

#### Scenario: Procedure redirect
- **WHEN** a guard is true and a procedure call answers with a redirect
- **THEN** the destination is shown without any confirmation

#### Scenario: Shard redirect to a document
- **WHEN** a guard is true and a shard answers with a redirect to a path that is not a page
- **THEN** the destination loads as a document without the browser asking

#### Scenario: Accepted navigation falls back
- **WHEN** the visitor accepted a navigation whose destination answers with a file
- **THEN** the document loads without the browser asking again

#### Scenario: Fragment removed
- **WHEN** a guard is true on `/form#x` and a handler goes to `/form`
- **THEN** the visitor is asked, as for any document load; going to `/form#y` asks nothing

### Requirement: Leave guards of the layouts
While a page region is on screen, an in-place navigation SHALL first ask
the guards inside the region. A layout's guard SHALL be asked once the
answer shows a body swap or the navigation falls back to a document load,
not for a redirect; a back or forward, and a `ui.Go` or `ui.Replace` that
loads a document, SHALL ask every guard up front. A visitor who refuses SHALL
keep the page, except as "A navigation the runtime cancels takes no one's
place" and "A navigation that ends during a pending back or forward" say of a
navigation under way that was aborted for the refused one. A refused question
SHALL leave no layout's question pending for a later navigation, and a
redirect, or a back or forward that is not asked, that replaces a navigation
under way SHALL ask no layout's guard.

#### Scenario: Layout guard on a page swap
- **WHEN** a guard of a layout is true and the visitor follows a link to a page of the same frame
- **THEN** no confirmation appears and the layout stays

#### Scenario: Layout guard on a body swap
- **WHEN** a guard of a layout is true and the destination has another frame
- **THEN** the confirmation appears once the answer arrived, and a refusal keeps the page

#### Scenario: Layout guard before a document load
- **WHEN** a guard of a layout is true and the destination answers with an HTTP redirect, another head, another build or a network failure
- **THEN** the confirmation appears; accepted, the layout's leave work runs before the document loads

#### Scenario: Back or forward with a layout guard
- **WHEN** a guard of a layout is true and the visitor goes back under the Navigation API
- **THEN** the confirmation appears before anything is fetched

#### Scenario: A redirect after a refused question
- **WHEN** a layout's guard is true, the visitor refuses the page's question at a link, and a redirect then leads to a page of another frame
- **THEN** only the page's question was asked and the redirect's page is shown (`browser/test/navigate.regionBounds.test.mjs`: `a redirect after a refused question asks no layout's guard`)

#### Scenario: A redirect or a back that replaces a link still loading
- **WHEN** a layout's guard is true, a link is still loading, and a redirect, or a back under the History driver, takes its place
- **THEN** no question is asked, the redirect's or the back's page is shown and no document loads (`navigate.regionBounds.test.mjs`: `a redirect that replaces a link still loading asks no layout's guard`, `a back that replaces a link still loading asks no layout's guard`)
