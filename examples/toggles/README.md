# Toggles

`Class` and `Style` make the `class` and `style` attributes follow state: each
class name has a condition, each style property a value. This page toggles a
class and a style with a checkbox, sizes a bar from a range field, and binds
a `<details>` element's open state. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/toggles
```

Try: clear the checkbox and watch the class `on` and the bold style leave the
text in the inspector; drag the range, the bar's width follows, and at 100 it
gets the class `full`. A property whose value is empty is left out, and the
attribute keeps the classes other code added. Close the panel with its
summary or its button, and `open:` follows either way.

- `app.templ`: the page `Toggles`. `Class(static, name, condition)` and
  `Style(static, property, value)` spread on an element, which they own the
  attribute of; `Format` turns the integer into the text of a width.
  `Bind(more)` on `<details>` binds its open state both ways: the server
  writes `open` while `more` is true, the visitor's toggle writes `more`, and
  `more.Set(false)` in a handler closes it.
- `toggles_test.go`: the class, the style and the `open` the server writes,
  and the four toggles on the wire, each naming what it adds or removes.

Read `docs/reactivity.md` (Class and style toggles) and `docs/templates.md`
(two-way bindings). After editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/toggles`.
