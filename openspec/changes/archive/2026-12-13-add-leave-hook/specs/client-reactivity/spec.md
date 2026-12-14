## ADDED Requirements

### Requirement: Leave handler
`on.Leave(func() { ... })`, spread on an element, SHALL run its function in
the browser when the page that holds the element is left in place, after
the listeners of `templstack:leave`, while the page's signals and elements
exist, at most once per leave. All leave handlers of the page SHALL start
together. It SHALL NOT run on the server, nor when the document goes away.

#### Scenario: Draft saved on leaving
- **WHEN** a page has a field bound to `draft` and an element with `on.Leave(func() { save.Call(draft.Get()) })`, the visitor types and clicks a link to another page
- **THEN** the server gets the call with the typed text before the other page is shown

#### Scenario: Closing the window
- **WHEN** the visitor closes the window
- **THEN** the leave handler does not run

### Requirement: Leave handlers of removed and kept elements
A leave handler SHALL belong to its element's part of the page: an element
removed before the leave (a shard rendered again without it) SHALL NOT run
it. An element kept whole (`Keep()`) is never bound, so a leave handler on
it or inside it SHALL never run; an element of the list form is bound on
each page, so its handler SHALL run when the page that bound it is left.

#### Scenario: Shard replaced the element
- **WHEN** a shard rendered again drops the element with a leave handler and the visitor then leaves the page
- **THEN** that handler does not run

### Requirement: Failures of leave handlers
A leave handler that throws or whose procedure call fails SHALL be reported
in the console as any handler failure, and SHALL NOT block, delay beyond the
limit, or cancel the navigation.

#### Scenario: Failing call
- **WHEN** a leave handler's procedure answers with status 500
- **THEN** the failure is reported and the destination is shown

### Requirement: Leaving by the page's own submit
A redirect answered to the page's own procedure call or form submission
SHALL leave the page like any navigation in place and run its leave
handlers; a handler that must not save then reads state the submitting
handler set.

#### Scenario: Publish redirects
- **WHEN** a click handler layers `publishing` with `true` and calls a procedure that redirects, and the page's leave handler saves a draft only while `publishing` is false
- **THEN** the leave handler runs and saves nothing
