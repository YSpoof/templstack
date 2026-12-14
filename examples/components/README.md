# Components

A component is a function of the template: it takes parameters, may wrap what
its caller writes inside it, and creates its own signals each time it is
called. One page, no layout: a `Panel` around two calls of `Counter`.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/components
```

Try: press `+1` on the first counter and see the second stay; `Reset` goes back
to the number each counter started from, and is disabled while it is there.

- `app.templ`: the page `Components`. `Panel(title)` renders `{ children... }`
  where the caller's braces put content; `Counter(id, start)` calls `State`
  in its body, so each call has a signal of its own.
- `components_test.go`: the panel holds both counters, each starts from its
  own number, and the two signals have two identities.

Read `docs/templates.md` (What you write, State and the render context). After
editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/components`.
