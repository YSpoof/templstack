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

The `/inbox` page shows a live shard per account: `inbox` is registered with
`ui.Live(ui.Audience(accountOf))`, the account of the page's session, and
the send buttons call `ui.InvalidateFor(inbox, account)`, so only that
account's open pages render it again (`accounts.go`). The sign-in form
starts a session; its answer makes the page's live connection again, for
the new account. Each send also emits the server event `arrived` for that
account (`ui.NewEvent` with `ui.Audience`, `ui.EmitFor`), which the page
shows as a toast: only the account's visible pages show it
(`docs/serverevents.md`).

The `/plans` page shows a team's plan, saves and members in a live shard,
`board`, which each change renders again in every window, often before the
call that made it has answered (`plans.go`). The handlers run to their end
all the same (`docs/shardstate.md`, Updated in place): a refused plan shows the
reason and checks the plan before again, Save shows "Saved" for a second,
and Remove gives the focus back to its button, which does nothing once the
row is gone.

Nothing here checks the visitor, as in a tool on one's own machine: the
sign-in has no password, and anyone who can load the pages can send to
either account, change the team and stop the tool. `main.go` listens on a
loopback address behind `ui.Hosts`, so no page of another site reaches it. A
tool others can reach puts its procedures behind a middleware that checks
the visitor (`examples/gate`; `docs/liveshards.md`, "Shutdown and quitting a
local tool").

    go run ./examples/live

Open http://127.0.0.1:8080 in two windows, start a job, then stop the tool.
For the inboxes, open http://127.0.0.1:8080/inbox in two browsers (or a
private window), sign in as ann in one and bob in the other, and send to
each. For the team, open http://127.0.0.1:8080/plans in two windows and
change the plan in one.

After editing, regenerate:
`go run ./cmd/templstack generate examples/live`.
