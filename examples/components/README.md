# Components

A component is a function of the template: it takes parameters, may wrap what
its caller writes inside it, and creates its own signals each time it is
called. One page, no layout: a `Panel` around two calls of `Counter`, and one
around a shared `Button` and `Dialog` of another package that take their
handlers and the dialog's ref from the page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/components
```

Try: press `+1` on the first counter and see the second stay; `Reset` goes back
to the number each counter started from, and is disabled while it is there.
`Add` counts clicks, `Open` opens the dialog and marks both buttons busy, and
its `Close` sets the page's state back to closed.

- `app.templ`: the page `Components`. `Panel(title)` renders `{ children... }`
  where the caller's braces put content; `Counter(id, start)` calls `State`
  in its body, so each call has a signal of its own. The page forwards
  `on.Click` to `kit.Button`, and `Join(dlg.Attr(), on.Close(...))` to
  `kit.Dialog`.
- `kit/kit.templ`: `Button(attrs, label, busy)` and `Dialog(attrs)`, which
  spread `{ attrs... }` on their own element; the button beside a reactive
  `Class`, so `attrs` must carry no `class`.
- `components_test.go`: the panel holds both counters, each starts from its
  own number, and the two signals have two identities; the shared components
  carry the markers the page forwards.
- `components_e2e_test.go`, with `testdata/e2eDriver.js`: in Chrome, `Add`
  changes the page's signal, `Open` opens the dialog through the page's ref
  and turns on the buttons' busy class, and `Close` runs the page's `on.Close` (`scripts/e2e.sh -run TestForwarded`).

Read `docs/templates.md` (What you write, State and the render context,
Handlers and refs passed to a component). After
editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/components`.
