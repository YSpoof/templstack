# Toggles

`Class` and `Style` make the `class` and `style` attributes follow state: each
class name has a condition, each style property a value. This page toggles a
class and a style with a checkbox, and sizes a bar from a range field. One
page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/toggles
```

Try: clear the checkbox and watch the class `on` and the bold style leave the
text in the inspector; drag the range, the bar's width follows, and at 100 it
gets the class `full`. A property whose value is empty is left out, and the
attribute keeps the classes other code added.

- `app.templ`: the page `Toggles`. `Class(static, name, condition)` and
  `Style(static, property, value)` spread on an element, which they own the
  attribute of; `Format` turns the integer into the text of a width.
- `toggles_test.go`: the class and the style the server writes, and the four
  toggles on the wire, each naming what it adds or removes.

Read `docs/reactivity.md` (Class and style toggles). After editing
`app.templ`, regenerate: `go run ./cmd/templstack generate examples/toggles`.
