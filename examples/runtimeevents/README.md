# Events for scripts

A page's own script works with the runtime through two events on `document`:
`templstack:shard` after a shard's markup changed, so the script sets up what
the new markup holds, and `templstack:error` when any request of the runtime
failed, so one message covers every procedure, stream, shard and form.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/runtimeevents
```

Try: press `Render again`: the stamp shows the next render, and its tooltip
says when the script set it up, again after each render. Press `Call a
failing procedure`: a thin bar shows at the top while it takes its 600 ms
(`data-templstack-busy`, styled in `app.templ`), then the procedure answers 500
and the message at the top says
which request failed and why (`status 500`). Stop the server and press it
again: the message says there is no connection (reason `network`).

- `events.js`: the script. `setUp` runs at load, on `templstack:shard` and on
  `templstack:navigate`; it is idempotent, since a render keeps the element
  and resets the attributes the script wrote. The `templstack:error` listener
  reads `kind`, `name`, `status` and `reason`.
- `server.go`: the shard `stamp`, the procedure `broken` (`cx.Fail(500)`),
  and `app`, the generated handler with `/events.js` beside it.
- `app.templ`: the page, loading `events.js` after `@ui.Scripts()`.
- `runtimeevents_test.go`: the page, the script and the two requests.
- The events in the browser: `browser/test/runtime.announce.test.mjs` and
  `browser/e2e/runtimeevents_e2e_test.go`.

Read `docs/reference.md` (Events, `data-templstack-busy`), `docs/shards.md`
(Scripts and shards) and `docs/server.md` (Failing with a status). After
editing, regenerate:
`go run ./cmd/templstack generate examples/runtimeevents`.
