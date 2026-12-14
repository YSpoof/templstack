## ADDED Requirements

### Requirement: Flash handler
`on.Flash(func(f on.FlashMessage) { ... })`, spread on an element, SHALL run
its function in the browser for each flash the runtime announces while the
element's part of the page lives, after the request's bookkeeping and after
the document's listeners of `templstack:flash`. `f.Kind` and `f.Text` SHALL be
the flash's kind and text. It SHALL NOT run on the server, nor for a flash a
page renders with `ui.Flashed`.

#### Scenario: Flash on a stay
- **WHEN** a page has `<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Kind + ":" + f.Text) })... }>` and a form submission in place answers with a stay that carries the flash `success`, `Added`
- **THEN** `last` holds `success:Added`, with no script of the page's own (proved end to end by `examples/toasts`)

#### Scenario: Flash of a procedure's result
- **WHEN** a flash handler reads `save.Pending()` and the answer of a `save` call carries a flash
- **THEN** it reads `false`

#### Scenario: Flash after a redirect
- **WHEN** a procedure sets a flash and redirects, and the destination is shown in place
- **THEN** no flash handler runs for it; the destination renders it from `ui.Flashed`

### Requirement: Failure handler
`on.Failure(func(f on.RequestFailure) { ... })`, spread on an element, SHALL
run its function for each failed request the runtime announces while the
element's part lives, after `Failed()` is set, `Pending()` ended and the
policy turn ended, and after the document's listeners of `templstack:error`.
`f.Kind`, `f.Name`, `f.Status` (an `int`, 0 without an answer) and `f.Reason`
SHALL be the event's fields.

#### Scenario: Procedure answered 500
- **WHEN** a page has `{ on.Failure(func(f on.RequestFailure) { msg.Set(f.Name + " " + Format(f.Status)) })... }` and a call of `posts.remove` is answered with status 500
- **THEN** `msg` holds `posts.remove 500`

#### Scenario: No answer
- **WHEN** a shard request fails without an answer
- **THEN** the handler gets `Kind` `shard`, `Status` 0 and `Reason` `network`

#### Scenario: Form with field errors
- **WHEN** a form submission is answered 422 with field errors
- **THEN** no failure handler runs

### Requirement: What flash and failure handlers may do
The function of `on.Flash` and `on.Failure` SHALL be a handler in what it may
contain: it may read and write signals, call procedures, read streams,
navigate, and call `Reset` and `Cancel` of a form. It receives no `rx.Event`:
a function with an event parameter SHALL fail the type check, and `Dispatch`
in it SHALL be refused at generation with a message that it needs the event
of an element.

#### Scenario: Reset in a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { signUp.Reset() })` and a flash is announced
- **THEN** generation succeeds and the form's errors and `Failed()` are cleared

#### Scenario: Retry from the handler
- **WHEN** a failure handler for a `drop` procedure calls it again
- **THEN** `Pending()` is false when the handler starts and the new call is sent

#### Scenario: Dispatch in a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { Dispatch("app:toast", f.Text) })`
- **THEN** generation fails at `Dispatch` with "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"

### Requirement: Only the runtime's announcements run these handlers
Flash and failure handlers SHALL run only when the runtime announces a flash
or a failure, never through the document's events. A `templstack:flash` or
`templstack:error` that a page script dispatches, also one the runtime
dispatched before and the script keeps, SHALL reach script listeners and
SHALL NOT run a handler. A script listener SHALL NOT change what a handler
gets nor keep it from running.

#### Scenario: Forged flash
- **WHEN** a page script dispatches `templstack:flash` on the document with the detail `{ kind: "success", text: "<b>x</b>" }`
- **THEN** no flash handler runs, and a script listener of the document gets the event

#### Scenario: Replayed event
- **WHEN** a script listener keeps the runtime's `templstack:error` event and dispatches it again on the document
- **THEN** the failure handlers ran once, for the runtime's announcement

#### Scenario: Detail changed by a script
- **WHEN** a script listener of `templstack:flash` sets `e.detail.text` to `forged` and calls `e.stopImmediatePropagation()`
- **THEN** the flash handlers run and get the flash's own text

#### Scenario: Order
- **WHEN** a script listener of `templstack:flash` and a flash handler both append to a list
- **THEN** the script listener's entry comes first, every time

### Requirement: Each handler gets its own value
Each flash or failure handler SHALL get its own copy of the value. A change a
handler makes to the fields of its value SHALL NOT reach another handler nor
the event's detail.

#### Scenario: Two handlers, one changes its value
- **WHEN** the first flash handler runs `f.Text = "x"` and the second reads `f.Text`
- **THEN** the second reads the flash's own text

### Requirement: Flash and failure handlers do not feed themselves
A flash or failure caused by a procedure call or stream read that a flash or
failure handler made, also after it awaited, SHALL NOT run flash or failure
handlers. The event SHALL still reach script listeners and `Failed()` SHALL
still be set. Failures of other requests, also while such a handler awaits,
SHALL run them.

#### Scenario: Failure handler whose call fails
- **WHEN** a failure handler calls `logError`, and that call fails while the server is unreachable
- **THEN** the handler ran once, `logError.Failed()` is set, and `templstack:error` for `logError` reaches script listeners

#### Scenario: Flash handler whose call answers with a flash
- **WHEN** a flash handler calls `markSeen`, whose answer carries a flash
- **THEN** no flash handler runs for that answer's flash

#### Scenario: Unrelated failure while the handler waits
- **WHEN** a failure handler awaits a call, and meanwhile a call made by a click handler fails
- **THEN** the failure handler runs again for the click handler's failure

### Requirement: Requests a handler causes without calling them
The rule against feeding themselves SHALL cover only calls the handler makes.
A failure of a call made by an `Effect` that a handler's signal write woke,
and of a shard request asked for by a handler's signal write or by the
refresh of a handler's call, SHALL run failure handlers as any failure does.

#### Scenario: Effect chain
- **WHEN** a failure handler sets `errors`, and an `Effect` of `errors` calls `report`, which fails
- **THEN** the failure handlers run for `report`

#### Scenario: Refresh of a handler's call
- **WHEN** a failure handler's call answers with a refresh of shard `log`, and that shard's request fails
- **THEN** the failure handlers run for the shard `log`

### Requirement: Flash and failure handlers belong to their element's part
Each flash or failure handler SHALL be registered while its element's part of
the page lives. After a navigation in place only the shown page's handlers
SHALL run; a shard rendered again SHALL leave one handler per marker of its
current content. Handlers SHALL run once per announcement each, in the order
the page registered them. A handler on or in a whole kept element is never
bound.

#### Scenario: Handler in a layout
- **WHEN** a layout holds a flash handler, the visitor navigates in place to another page of the layout, and a call there answers with a flash
- **THEN** the handler runs once, that of the page shown

#### Scenario: Element kept by its attributes
- **WHEN** an element with `Keep("class")` and a flash handler is on both pages of a navigation in place, and a flash is announced after it
- **THEN** the handler runs once

#### Scenario: Whole kept element
- **WHEN** an element with `Keep()` holds a flash handler
- **THEN** no handler is registered on any page, and in development mode the console says once that bindings inside a kept element are not bound

#### Scenario: Two handlers
- **WHEN** a page holds two elements with a failure handler each and one call fails
- **THEN** each handler runs once
