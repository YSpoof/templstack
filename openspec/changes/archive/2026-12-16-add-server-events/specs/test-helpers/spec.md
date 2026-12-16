## ADDED Requirements

### Requirement: Recording server events
`uitest.RecordEmits(t)` SHALL return a recorder whose `Taken()` lists every
accepted `ui.Emit` and `ui.EmitFor` since the call, in order, as
`uitest.ServerEvent{Name, Audience, Detail}`, until the test's cleanup;
it SHALL need no connection and no goroutine, and work in a
`testing/synctest` bubble.

#### Scenario: Job done
- **WHEN** a test records emits and calls a procedure that runs `ui.EmitFor(jobDone, "a1", "ok")`
- **THEN** `Taken()` is `[{Name: "tool:jobDone", Audience: "a1", Detail: "ok"}]`

### Requirement: Observing a live connection
`Client.Live(page)` SHALL open the live connection the answer `page` would
hold while shown, listing each live shard it places with its marker's
generation and each server event a handler of it listens to, with the
client's cookies; `Shards()` and `Events()` SHALL return what the open
frame kept and `Next()` the next frame other than a ping, waiting for it.
The connection SHALL end with the test or `Close()`.

#### Scenario: The wake alone brings the rows
- **WHEN** a test opens `Client.Live` for a page with live shard `tool.cards` and calls `ui.Invalidate(cards)`
- **THEN** `Next()` returns a refresh frame naming `tool.cards`

#### Scenario: Event for the page
- **WHEN** a test opens `Client.Live` for a page whose handler listens to `player:toast` and calls `ui.Emit(toast, "Saved")`
- **THEN** `Events()` lists `player:toast` and `Next()` returns the event with detail `Saved`

### Requirement: Attaching a stream in a test
`Live.Attach(stream, args...)` SHALL attach a stream to the connection as
the runtime does, with the next ID, and return the attach request's answer;
the stream's frames SHALL then come from `Next()`, a value frame decoded by
`uitest.LiveValue`.

#### Scenario: Clock on the connection
- **WHEN** a test attaches a restarting clock stream and reads two frames
- **THEN** they are the attach frame and a value frame, and `uitest.LiveValue[Time]` reads the value
