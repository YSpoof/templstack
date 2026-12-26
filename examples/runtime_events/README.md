# Events for scripts

A page's own script works with the runtime through events on `document`:
`templstack:shard` after a shard's markup changed, so the script sets up what
the new markup holds, `templstack:error` when any request of the runtime
failed, so one message covers every procedure, stream, shard and form, and
`templstack:beforeshard` before a shard's update, which the script may hold.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/runtime_events
```

Try: press `Render again`: the stamp shows the next render, and its tooltip
says when the script set it up, again after each render. Press `Call a
failing procedure`: a thin bar shows at the top while it takes its 600 ms
(`data-templstack-busy`, styled in `app.templ`), then the procedure answers 500
and the message at the top says
which request failed and why (`status 500`). Stop the server and press it
again: the message says there is no connection (reason `network`).

The ticker renders again every second. Press `Press and hold` and keep it
down: the tick stops, since the script holds the shard's updates while a
pointer (mouse, pen or finger) is down inside it; release it: the click is
counted and the waiting update is applied. For a press the runtime does this by
itself, also without the script: every shard waits for a press inside it or on
something after it in the document (`docs/runtimeevents.md`). Copy the recipe, at the end of `events.js`, for a wait of your own, as a
gesture or an animation the runtime knows nothing of. On a primary press
inside the shard (`pointerdown` with `isPrimary`, button 0 and no Ctrl) it
makes a promise, which every `templstack:beforeshard` of that shard holds
(`e.detail.hold`);
that pointer's `pointerup` or `pointercancel` resolves it in a later task,
after the click a mouse release dispatches. A press that opens the context
menu (another button, or Ctrl+click on macOS) gets no `pointerup`, so it
holds nothing, and `contextmenu` on the document or `blur` of the window
releases a hold too. The runtime waits 5 seconds at most, its own wait for
the press included, then applies the update anyway.

What it does not do: it does not ignore a click on a control that moved
under the pointer (an update applied after the 5 seconds). Where a wrong
click costs, add this guard beside the recipe: a click inside the shard after
an update since its `pointerdown` is dropped.

```js
let moved = false;
ticker.addEventListener("pointerdown", () => (moved = false), true);
document.addEventListener("templstack:shard", (e) => e.detail.name === "runtimeevents.ticker" && (moved = true));
ticker.addEventListener("click", (e) => moved && e.detail > 0 && (e.preventDefault(), e.stopPropagation()), true);
```

A click from the keyboard (`e.detail` 0) has no press to protect and passes.

- `events.js`: the script. `setUp` runs at load, on `templstack:shard` and on
  `templstack:navigate`; it is idempotent, since a render keeps the element
  and resets the attributes the script wrote. The `templstack:error` listener
  reads `kind`, `name`, `status` and `reason`.
- `server.go`: the shard `stamp`, the procedure `broken` (`cx.Fail(500)`),
  the polled shard `ticker` and its procedure `press`, and `app`, the
  generated handler with `/events.js` beside it.
- `layout.templ`: the document, loading `events.js` after `@ui.Scripts()`,
  with the busy bar's `<style>`.
- `app.templ`: the page.
- `runtime_events_test.go`: the page, the script and the requests.
- The events in the browser: `browser/test/runtime.announce.test.mjs`,
  `browser/test/runtime.shardhold.test.mjs`,
  `browser/e2e/shardpress_e2e_test.go` (a press without a script),
  `browser/e2e/runtimeevents_e2e_test.go` and
  `browser/e2e/shardhold_e2e_test.go`, which presses the ticker's button
  with a real pointer and runs this `events.js`.

Read `docs/runtimeevents.md`, `docs/reference.md` (`data-templstack-busy`),
`docs/shardstate.md` (Scripts and shards) and `docs/serveranswers.md` (Failing
with a status). After
editing, regenerate:
`go run ./cmd/templstack generate examples/runtime_events`.
