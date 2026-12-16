# Toasts

A toast stack with no script of the page's own: a reactive component in the
layout. `on.Flash` adds the flash of an answer in place, `on.Failure` a
message for a failed request, and the flash of a redirect is the stack's
first state, rendered from `ui.Flashed`. Each toast goes by its button or
after its seconds, counted down by one `on.Interval`.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/toasts
```

Try: save a note: the form stays and the toast `Saved “...”.` shows (a stay
with a flash). Press `Break something`: the procedure answers 503 and the
toast `Something went wrong. Try again.` shows. Publish a title: the form
redirects, and the page shows `Published “...”.` from its first render. Close
a toast with its button, or wait: a flash goes after 5 seconds, a failure
after 8.

- `app.templ`: the layout and its stack, `Toasts`, with the three triggers;
  the page, with a form that stays, a button whose procedure fails and a
  form that redirects.
- `toasts.go`: the stack's functions (`pushed`, `ticked`, `at`), which the
  browser runs translated, `firstToasts`, which runs on the server only, and
  the forms and the procedure.

What the expression language lacks, worked around: a list that grows in the
browser (the stack renders `maxToasts` fixed slots, hidden while empty; on
removal the later texts shift up a slot, and `aria-live` reads them again),
a clock (each toast counts seconds down) and a one-shot timer (one
`on.Interval` of a second for the whole stack).

The stack is one `aria-live="polite"` region for flashes and failures
alike: a failure's message asks for nothing urgent, so it waits its turn. An
application whose failures must interrupt gives them a region of their own
with `role="alert"`.

Do not keep the stack whole with `Keep()` across navigations: nothing inside
a whole kept element is bound, so its handlers never run. Keep it by a list
of names (`Keep("class")`) or let each page render it, as here.

`examples/runtime_events` shows the same events for a page's own script.

Guides: `docs/triggers.md` (Flash and failure handlers),
`docs/sessions.md` (Flash messages). The end-to-end test drives it in
Chrome: `scripts/e2e.sh -run TestToastsInTheBrowser`.

After editing, regenerate: `go run ./cmd/templstack generate examples/toasts`.
