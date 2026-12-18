# Proposal

## Why

Two behaviours of resources could be tested only by hand-writing the
browser's requests: the sets a page shows that ride in a mutation's answer
(`ui.Refreshes`), and the live connection that lists a live resource and
answers frames. A test could not say "this page shows `posts` for page 2,
call the procedure, and read what rode".

## What Changes

- `Client.ShowingResources(Shown(res, args...)...)` returns the same visitor
  sending, with its next calls and submissions in place, the sets a page
  shows; `Answer.Carried(res, args...)` returns the item the answer carries
  for a set, as the answer of the resource's own request.
- `Listening(res)` and `ListeningAt(res, gen)` list a live resource on
  `Client.Live(page, ...)` with the generation of the page's table or one
  stated; `Live.Resources()` returns what the connection kept; `Next()`
  returns the frame of a live resource as kind `resource`.
- Each helper refuses what the runtime would not send, failing the test.

## Capabilities

### Modified Capabilities

- `test-helpers`: "Observing a live connection"; added requirements for the
  resources of a call and a submission.

## Out of scope

Reading the generation a page holds, the browser's quiet refresh, a
resource's data in a frame (frames carry none).
