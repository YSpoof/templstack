# Counter

Signals in the browser: a count that buttons change, a value derived from it,
and a number field bound to a second signal, the step. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/counter
```

Try: press `+ step` and `- step`; change the step in the field and press again;
watch "twice that" and "even or odd" follow; `Reset` is disabled at zero. View
the page's source: the server rendered the same values the browser starts from.

- `app.templ`: the page. `State` makes a signal, `Derived` a value computed
  from signals, `Bind` ties the field to `step`, `on.Click` runs in the browser.
- `counter_test.go`: the server renders the starting state.

Read `docs/templates.md` (state, handlers, fields) and `docs/reactivity.md`
(derived values). After editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/counter`.
