## ADDED Requirements

### Requirement: View transitions are opted in
A navigation in place SHALL run inside a view transition only when the page
being left asks for it with `data-templstack-transition`, any value but
`off`: on the link or form that started it or an ancestor, the `html` element
included, or, for a navigation without one (back, forward, `ui.Go`,
`ui.Replace`, `ui.Back`, a redirect), on the `html` element. `off` on the
element or any ancestor SHALL win.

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

#### Scenario: Back
- **WHEN** a visitor goes back to a page shown in place on a page that opted in
- **THEN** `:active-view-transition-type(back)` matches during the transition, with and without the Navigation API

### Requirement: When no view transition starts
The swap SHALL run without a view transition when the browser lacks the API,
the visitor prefers reduced motion, the document is hidden, the browser
already animated the traversal, the navigation keeps the page on screen, or
it loads a document.

#### Scenario: Browser without the API
- **WHEN** a page that opted in runs in a browser without `document.startViewTransition`
- **THEN** the navigation shows the destination as without the attribute

#### Scenario: Reduced motion
- **WHEN** the visitor prefers reduced motion
- **THEN** no view transition is started

### Requirement: The new state is complete when captured
Inside the transition's update the runtime SHALL show the destination, bind
it and scroll as without a transition, so the captured new state holds the
final page and position. An update whose navigation was superseded SHALL
change nothing.

#### Scenario: Fragment destination
- **WHEN** a page that opted in follows a link to `/doc#part` in place
- **THEN** the new state is captured scrolled to `part`

#### Scenario: Two quick clicks
- **WHEN** a visitor clicks two links quickly on a page that opted in
- **THEN** the page ends on the second destination and the first transition's animation is skipped

### Requirement: A transition the browser does not start in time is abandoned
When the browser has not called a view transition's update 500 ms after the
transition started, the runtime SHALL call `skipTransition()`; when the
update still has not run 100 ms later, the runtime SHALL run it itself, once.
This applies to navigations and shard updates alike.

#### Scenario: No frame rendered
- **WHEN** a page that opted in navigates in place in headless Chrome under a virtual time budget, which renders no frame
- **THEN** the destination is shown without a transition, its address and page agree, and the pending marks end

#### Scenario: A late update call
- **WHEN** the browser calls an abandoned transition's update after the runtime ran it
- **THEN** nothing changes a second time

### Requirement: A navigation with a view transition ends when the page is shown
A navigation SHALL count as done when the transition's update ran, not when
its animation ends: `templstack:navigate` fires, the focus is reset and the
next navigation may start as without a transition.

#### Scenario: Event during the animation
- **WHEN** a page that opted in navigates in place with a one-second animation
- **THEN** `templstack:navigate` fires before the animation ends
