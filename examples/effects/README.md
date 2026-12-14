# Effects

`@Effect(value, apply)` calls `apply` in the browser each time `value`
changes. Here the value is a quantity; the function counts the changes and
notes whether the quantity is even or odd. A second effect calls a procedure
each time a search term changes, and shows how many words hold it. One page,
no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/effects
```

Try: press `+` and `-`, or type in the field; the changes count and the last
quantity follow. Type in the search field: each change asks the server,
and the count follows. Reload: the effects did not run when the page
started, so the count is 0, the last quantity is `none` and nothing is
counted. View the page's source: each effect is one comment marker and
renders nothing.

- `app.templ`: the page `Effects`. Only the first argument of `Effect` is
  tracked: the function sets other signals without calling itself again.
- `count.go`: the procedure `effects.count`, which the second effect calls.
  Its argument comes from the browser, so its work is bounded.
- `effects_test.go`: the starting state, which the server rendered without
  running the effects, the marker each effect writes, and the procedure's
  answers.

Read `docs/reactivity.md` (Effects). After editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/effects`.
