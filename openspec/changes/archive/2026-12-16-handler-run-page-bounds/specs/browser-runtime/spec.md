## MODIFIED Requirements

### Requirement: A handler's run ends with its page
The run of an event handler, and of the triggers `mount`, `flash` and
`failure`, SHALL belong to its page: when its part of the page is replaced
while it waits for a procedure call, the statements after the call SHALL
run, and its later calls SHALL be sent; its writes SHALL reach the signal
of the same identity. When the page is left by in-place navigation, the
code after a wait under way, a procedure call's or `ui.CopyText`'s, SHALL
NOT run, and nothing SHALL be reported.

#### Scenario: Shard replaced during a call
- **WHEN** a click handler inside a shard runs `msg.Set(save.Call(id))` and the shard's content is replaced before the result arrives
- **THEN** `msg` is set when the result arrives and the new content shows it

#### Scenario: Second call after the render
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent with the page's token and the statement after it runs

#### Scenario: Row removed during the call
- **WHEN** the shard's new content no longer holds the handler's row
- **THEN** the handler runs to its end, writes to signals the content still holds show, and nothing is reported

#### Scenario: Page left during a call
- **WHEN** a handler waits for a procedure and the page is left by in-place navigation before the result arrives
- **THEN** the statements after the call do not run, nothing is reported and nothing of the answer is announced

#### Scenario: Page left during a copy
- **WHEN** a handler runs `ok := ui.CopyText(t); ui.Go("/next")` and the page is left by in-place navigation before the clipboard answers
- **THEN** nothing navigates, dispatches, writes or acts on an element afterwards, and nothing is reported

### Requirement: A second timer from the same call site replaces the first
A call of `ui.After` SHALL cancel the timer still pending from the same
call site of the same binding before it starts its own; a call in a loop
is one call site. The handler's binding on an element a render of its
shard kept SHALL count as the same binding. Timers of other call sites,
and of other bindings of the same code, SHALL not be affected.

#### Scenario: Clicked twice
- **WHEN** a button whose handler shows a check and calls `ui.After(2500*time.Millisecond, ...)` to hide it is clicked at 0 and at 2 seconds
- **THEN** the check hides at 4.5 seconds, not at 2.5

#### Scenario: Two buttons of one loop
- **WHEN** two buttons rendered from the same handler code are clicked one after the other
- **THEN** each one's function runs after its own delay

#### Scenario: Clicked again after a render
- **WHEN** Save shows "Saved" and calls `ui.After(1*time.Second, ...)` to hide it, its shard renders again and keeps the button, and Save is clicked again half a second later
- **THEN** "Saved" hides a second after the second click, not after the first

### Requirement: A run's reference reaches its own element
A ref decoded by a render SHALL act on the element that render bound for its
identity while that element is in the page, and SHALL do nothing, throwing
nothing, once it is not, also when the identity names another element now,
or once the ref's page was left. A ref whose identity that render did not
bind SHALL act on the element the identity names when the method runs.

#### Scenario: Element kept by the render
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again and the morph kept the element
- **THEN** that element gets the focus

#### Scenario: Identity moved to another element
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again, its element was removed and the identity now names another element
- **THEN** neither element gets the focus and nothing is thrown

#### Scenario: Keyed row moved
- **WHEN** a handler of a keyed row awaiting a call calls `Focus` on its ref after the row moved, and the identity now names another row's element
- **THEN** the row's own element gets the focus

#### Scenario: Page left
- **WHEN** a ref of a page left by in-place navigation is used, and its element was carried into the next page with `data-templstack-keep`
- **THEN** nothing happens and nothing is thrown
