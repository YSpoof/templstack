## ADDED Requirements

### Requirement: Timers of ui.After belong to their part of the page
A timer that `ui.After` starts SHALL run its function once after the
delay. It SHALL belong to the binding whose handler, trigger or `Effect`
function started it, and SHALL be cancelled when that binding's part of
the page is released, a page left included.

#### Scenario: Fires once
- **WHEN** a click handler calls `ui.After(2500*time.Millisecond, func() { copied.Set(false) })`
- **THEN** `copied` is false 2.5 seconds later, and the function does not run again

#### Scenario: Released before the delay
- **WHEN** the shard that holds the button is rendered again before the delay ends
- **THEN** the function does not run

### Requirement: A second timer from the same call site replaces the first
A call of `ui.After` SHALL cancel the timer still pending from the same
call site of the same binding before it starts its own; a call in a loop
is one call site. Timers of other call sites, and of other bindings of the
same code, SHALL not be affected.

#### Scenario: Clicked twice
- **WHEN** a button whose handler shows a check and calls `ui.After(2500*time.Millisecond, ...)` to hide it is clicked at 0 and at 2 seconds
- **THEN** the check hides at 4.5 seconds, not at 2.5

#### Scenario: Two buttons of one loop
- **WHEN** two buttons rendered from the same handler code are clicked one after the other
- **THEN** each one's function runs after its own delay

### Requirement: Copying text in the browser
`ui.CopyText(text)` SHALL write `text` to the clipboard with
`navigator.clipboard.writeText` and give true once the write succeeded;
false without `navigator.clipboard` (a page that is not a secure context)
or when the write is refused. The handler SHALL go on after it either way.

#### Scenario: Refused write
- **WHEN** the browser rejects the write
- **THEN** the call gives false and the handler's else branch runs

#### Scenario: No clipboard
- **WHEN** the page has no `navigator.clipboard`
- **THEN** the call gives false and nothing is thrown

### Requirement: Vibrating in the browser
`ui.Vibrate` SHALL call `navigator.vibrate` with the durations in
milliseconds, and do nothing, and throw nothing, where `navigator.vibrate`
is missing or throws.

#### Scenario: No vibration support
- **WHEN** a handler calls `ui.Vibrate(20*time.Millisecond)` in a browser without `navigator.vibrate`
- **THEN** nothing happens and the handler goes on

### Requirement: Posting to the page's service worker
`ui.PostToWorker(message)` SHALL post the string to the active worker of
the registration that `navigator.serviceWorker.ready` gives, also before
the worker controls the page, and do nothing, and throw nothing, without
`navigator.serviceWorker` or where reading it throws.

#### Scenario: Posted on mount
- **WHEN** an `on.Mount` handler calls `ui.PostToWorker("hello")` on the first load of a page with the application's own worker
- **THEN** the worker receives `hello` once it is active

#### Scenario: No service worker
- **WHEN** the page has no `navigator.serviceWorker`
- **THEN** nothing happens and nothing is thrown
