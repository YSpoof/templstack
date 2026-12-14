# live

A local tool that runs a job and shows its progress in every open window,
through a live shard: `cards` is registered with `ui.Live()`, and the job's
goroutine calls `ui.Invalidate(cards)` after each step. Every visible page
that shows the card holds one connection to the server and renders the card
again when a frame names it.

The stop button follows the quit recipe of `docs/liveshards.md`: the procedure
sets `stopping`, aborts the job, invalidates every live shard (the card
then renders `ui.Redirect("/stopped")`, so every visible window follows),
sends its own page to `/stopped`, and shuts the server down after a grace
period of two seconds.

    go run ./examples/live

Open http://127.0.0.1:8080 in two windows, start a job, then stop the tool.
