## RENAMED Requirements

- FROM: `### Requirement: Calls end with their page part`
- TO: `### Requirement: A handler's run ends with its page`

## MODIFIED Requirements

### Requirement: A handler's run ends with its page
The run of an event handler, and of the triggers `mount`, `flash` and
`failure`, SHALL belong to its page: when its part of the page is replaced
while it waits for a procedure call, the statements after the call SHALL
run, and its later calls SHALL be sent; its writes SHALL reach the signal
of the same identity. When the page is left by in-place navigation, the
code after a call under way SHALL NOT run, and nothing SHALL be reported.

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

### Requirement: Queued calls
With the policy `queue` a call SHALL be sent only after every earlier call of
the procedure on the page has ended, in the order the calls were made. A
failed call SHALL NOT stop the calls behind it; a call answered with a
redirect SHALL drop every call waiting behind it; a waiting call whose page
is left SHALL NOT be sent, nor one of an `Effect` function or a restarting
trigger whose part of the page is released.

#### Scenario: Queued saves
- **WHEN** a handler calls `save`, declared with `ui.Queue`, three times in a row
- **THEN** the second request is sent after the first answer and the third after the second

#### Scenario: Failure in a queue
- **WHEN** the first of two queued calls fails
- **THEN** the second is sent after it

#### Scenario: Redirect in a queue
- **WHEN** the first of two queued calls is answered with a redirect
- **THEN** the second is not sent and its handler stops

#### Scenario: Handler's part rendered again while its call waits
- **WHEN** a click handler inside a shard makes a queued call that waits behind another, and the shard renders again
- **THEN** the waiting call is sent when the earlier one ends, and one of an `Effect` of that shard is not

### Requirement: Timers of ui.After belong to their part of the page
A timer that `ui.After` starts SHALL run its function once after the
delay. A timer started by an event handler or by the triggers `mount`,
`flash` or `failure` SHALL belong to the page: a render of its part SHALL
NOT cancel it, and leaving the page SHALL. A timer started by an `Effect`
function or by the triggers `visible`, `size` or `interval` SHALL be
cancelled when its part of the page is released, a page left included.

#### Scenario: Fires once
- **WHEN** a click handler calls `ui.After(2500*time.Millisecond, func() { copied.Set(false) })`
- **THEN** `copied` is false 2.5 seconds later, and the function does not run again

#### Scenario: Released before the delay
- **WHEN** the page that holds the button is left by in-place navigation before the delay ends
- **THEN** the function does not run

#### Scenario: Shard rendered again before the delay
- **WHEN** the shard that holds the button is rendered again before the delay ends
- **THEN** the function runs after the delay

#### Scenario: Effect's timer released before the delay
- **WHEN** an `Effect` function inside a shard calls `ui.After` and the shard is rendered again before the delay ends
- **THEN** the function does not run

## ADDED Requirements

### Requirement: Runs the new content starts again stop at the call
The run of an `Effect` function and of the triggers `visible`, `size` and
`interval`, which the new content runs again, SHALL stop at a call under
way when its part of the page is replaced, without a report; a stream read
SHALL end with its part.

#### Scenario: Effect replaced during a call
- **WHEN** an `Effect` function inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run, and the new content's effect runs its own call when its value changes

#### Scenario: Interval replaced during a call
- **WHEN** an `on.Interval` handler inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run

### Requirement: A run's reference reaches its own element
A ref decoded by a render SHALL act on the element that render bound for its
identity while that element is in the page, and SHALL do nothing, throwing
nothing, once it is not, also when the identity names another element now.
A ref whose identity that render did not bind SHALL act on the element the
identity names when the method runs.

#### Scenario: Element kept by the render
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again and the morph kept the element
- **THEN** that element gets the focus

#### Scenario: Identity moved to another element
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again, its element was removed and the identity now names another element
- **THEN** neither element gets the focus and nothing is thrown

#### Scenario: Keyed row moved
- **WHEN** a handler of a keyed row awaiting a call calls `Focus` on its ref after the row moved, and the identity now names another row's element
- **THEN** the row's own element gets the focus
