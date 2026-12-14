## ADDED Requirements

### Requirement: Optimistic values are a layer
`SetOptimistic(v)` SHALL NOT change the signal's value. It SHALL add a layer
owned by the run that set it, and every reader in the browser (text,
attributes, toggles, derived values, effects, two-way bindings and `Get` in
handlers) SHALL see the newest live layer, or the value when there is none.
`Set` during a layer SHALL write the value, which SHALL show when the layers
end.

#### Scenario: Shown at once
- **WHEN** a handler runs `done.SetOptimistic(true)` before an awaited call, with `done` holding `false`
- **THEN** a text bound to `done` shows `true` before the call is answered

#### Scenario: Reads see the layer
- **WHEN** a handler runs `count.SetOptimistic(count.Get() + 1)` twice in quick succession with `count` holding 10
- **THEN** the page shows 12

#### Scenario: Set under a layer
- **WHEN** another handler runs `done.Set(false)` while a layer of `done` shows `true`
- **THEN** the page keeps showing `true` until the layer ends, then shows `false`

### Requirement: Runs
Each invocation of an event handler (on an element, the window or the
document), of a trigger (`on.Visible`, `on.SizeChange`, `on.Interval`) and
each execution of an `Effect` function SHALL be a run of its own, passed to
the translated function after its arguments.

#### Scenario: A trigger's run
- **WHEN** an `on.Interval` handler runs `status.SetOptimistic("saving")` and awaits a call that fails
- **THEN** `status` shows `saving` while the call is under way and its value after the failure

#### Scenario: An effect's run
- **WHEN** an `Effect` function layers `saved` with `true` and awaits a call that answers
- **THEN** `saved` shows `true` while the call is under way, and the value the function wrote afterwards once the run has ended

### Requirement: How long an optimistic value shows
A run's layers SHALL end together once the run has ended (returned, or
stopped at any call) and every shard request of the document that is
pending once the run's last writes are applied has ended (answered, failed,
refused, not sent, or superseded). Pending SHALL mean what a shard's
`Pending()` means. A request queued after that moment SHALL NOT be waited
for, and the wait SHALL last at most 30 seconds.

#### Scenario: Result written by the handler
- **WHEN** a handler runs `done.SetOptimistic(true); done.Set(toggle.Call(id))` and the call answers `true`
- **THEN** the page shows `true` throughout, with no moment showing `false`

#### Scenario: Refresh caused by the call
- **WHEN** the call's answer names a shard in `X-Templstack-Refresh`
- **THEN** the layer shows until that shard's new content is shown, and both change in the same task, before the page is painted

#### Scenario: Failed call
- **WHEN** the call answers 500
- **THEN** the handler stops at the call and the page shows the value the signal held before, once the shard requests of that moment have ended

#### Scenario: Redirected call
- **WHEN** the call answers with a redirect
- **THEN** the layer shows until the destination replaces the page

#### Scenario: Later request not waited for
- **WHEN** the visitor types into a search shard after the run ended
- **THEN** the layer ends without waiting for that search's request

#### Scenario: Shard request that never answers
- **WHEN** a run ends while a shard request is under way that never answers
- **THEN** the layer ends 30 seconds later

#### Scenario: Dropped call
- **WHEN** a procedure with the `Drop` policy has a call under way and a second click layers `done` and calls it again
- **THEN** the second call is dropped, its layer ends, and the first click's layer shows again

#### Scenario: Replaced call
- **WHEN** a procedure with the `Latest` policy has a call under way from a run that layered `query` with `a`, and a second run layers it with `ab` and calls it again
- **THEN** the first run ends when its call is replaced, and `ab` shows until the second run's layers end

#### Scenario: Stream
- **WHEN** a handler layers `status` with `loading` and reads a stream with `Each`
- **THEN** the layer shows until the stream has ended and the shard requests of that moment have ended

#### Scenario: Debounced shard
- **WHEN** the run's last write changes an argument of a shard whose requests wait for a delay
- **THEN** the layer shows until that delay has passed and the request that follows has ended

#### Scenario: Lazy shard not loaded
- **WHEN** the run's last write changes an argument of a lazy shard instance that has not loaded
- **THEN** the layer does not wait for that instance

### Requirement: Overlapping optimistic values
A signal's layers SHALL be ordered by their last `SetOptimistic`; a run that
sets the signal again SHALL replace its own layer and make it the newest. A
run that ends SHALL remove only its own layers.

#### Scenario: Two clicks, answers in order
- **WHEN** click 1 layers `done` with `true` and calls A, click 2 layers it with `false` and calls B, then A answers `true` and its handler writes it, then B answers `false` and its handler writes it
- **THEN** the page shows `true`, then `false` from click 2 until the end, and never `true` again after click 2

#### Scenario: First call fails
- **WHEN** click 1 layers `count` with 11 and click 2 with 12, and call 1 fails while call 2 is under way
- **THEN** the page keeps showing 12 until run 2 ends, then shows the signal's value

### Requirement: Bound fields end optimistic values
The visitor's input into a field bound to a signal SHALL write the signal's
value and end every layer of that signal. With `Lazy` or `Debounce` the
layers SHALL end when the waiting write is made; a click on a checkbox or
radio SHALL end them once it is not cancelled, and a cancelled click SHALL
change neither the value nor the layers.

#### Scenario: Typing during a layer
- **WHEN** a handler layered `title` with `Draft` and the visitor types `Notes` into the field bound to `title`
- **THEN** the field and every reader show `Notes`

#### Scenario: Cancelled click over a guess
- **WHEN** a handler layered `done` with `true` over `false`, the visitor clicks the bound checkbox and a listener cancels the click, then the handler's call fails
- **THEN** `done` keeps the value `false` throughout and shows `false` once the run has ended

#### Scenario: Debounced field
- **WHEN** a handler layered `title` with `Draft` and the visitor types into a field bound to `title` with `Debounce`
- **THEN** the layer shows until the delay has passed, then the field's text shows everywhere

### Requirement: Optimistic values end with their page
Layers SHALL belong to the page's signals: navigation in place SHALL drop
them with the page, and a page restored from the back-forward cache SHALL
show no layer.

#### Scenario: Back to a cached page
- **WHEN** a call redirected while a layer showed, the destination loaded as a document, and the visitor goes back
- **THEN** the restored page shows the signal's value, not the layer
