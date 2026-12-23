# Events

A handler is a function of package `on`, spread on an element. It runs in the
browser each time the event fires, never on the server, and may take an
`Event` for what the event carries: `e.Value()`, `e.Key()` and
`e.Checked()`. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/events
```

Try: press `Click`; type in the first field and watch the text follow;
press keys in the second field (`Enter`, `ArrowUp`, a letter) and read the
key's name; check and uncheck the box. The custom event has no source in
this page, so fire it from the browser's console, which is no code of the
example:
`document.querySelector('.custom').dispatchEvent(new Event('item-added'))`.

- `app.templ`: the page `Events`. `on.Click`, `on.Input` with `e.Value()`,
  `on.KeyDown` with `e.Key()`, `on.Change` with `e.Checked()`, and
  `on.Event("item-added", ...)` for a name that is not a standard event.
- `events_test.go`: the starting state, and the five handlers on the wire,
  each marker naming its event.

Read `docs/templates.md` (Event handlers) and `docs/expressionhandlers.md` (Events).
After editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/events`.
