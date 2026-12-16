## MODIFIED Requirements

### Requirement: Where the event started
`e.TargetMatches(selector)` SHALL be true when the event's target as the
handler's element sees it (the host of a shadow root the event came from; a
text node's parent element) or one of its ancestors matches the selector,
below the element the handler is on, which does not count; for a window or
document handler every ancestor counts. It SHALL be read the first time the
run asks and an invalid selector SHALL make the handler fail.

#### Scenario: Button inside a list
- **WHEN** a list's click handler asks `e.TargetMatches("button")` for a click on a span inside a button of the list
- **THEN** it is true

#### Scenario: The list itself
- **WHEN** the list is a `<menu class="x">` and the handler asks `e.TargetMatches(".x")` for a click on empty space of the list
- **THEN** it is false

#### Scenario: Inside a custom element
- **WHEN** a list's click handler asks `e.TargetMatches("my-item")` for a click on a button inside the open shadow root of a `<my-item>` of the list
- **THEN** it is true, and `e.TargetMatches("button")` is false

### Requirement: Going back or elsewhere
`ui.BackOr(to)` SHALL go back one entry when the browser has an earlier
entry of the page's session to go back to, and otherwise navigate to `to`
replacing the current entry, as `ui.Replace(to)`. With the Navigation API
the earlier entry SHALL be `navigation.canGoBack`, and the back SHALL be the
frame's own (`navigation.back()`); without it, an earlier entry the runtime
made in place, so that from an entry the application made the destination
is shown.

#### Scenario: Opened directly
- **WHEN** a page opened by its address calls `ui.BackOr("/list")`
- **THEN** the page `/list` replaces it

#### Scenario: Reached from the list
- **WHEN** the visitor came from `/list` by a link followed in place and the page calls `ui.BackOr("/list")`
- **THEN** the browser goes back one entry

#### Scenario: An entry of the application
- **WHEN** the first entry holds a state of the application, the visitor follows a link in place and goes back, and the page calls `ui.BackOr("/list")` without the Navigation API
- **THEN** the page `/list` replaces that entry
