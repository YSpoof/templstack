# Lists

A signal can hold a struct or a slice of structs. A value is never changed in
place: `Append`, `With` and `Without` return a new slice, a field of a struct
is changed in a copy, and `Set` stores the result. This page keeps a list of
todos and shows it with a `for` loop, which the browser renders again when
the list changes. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/lists
```

Try: press `Add` a few times and watch the rows come; press `Toggle the
first` and watch it cross out and back; press `Remove the first` until the
list is empty, when both buttons are disabled. View the page's source: the
server rendered the same rows the browser starts from, between two
`<!--ts% ...-->` comments.

- `todo.go`: the struct. Its fields are exported, which a value in state needs.
- `app.templ`: the page `Lists`. `Append` adds an item, `Without(s, 0)` removes
  the first, `With(s, 0, first)` stores a changed copy of it; the `for` loop
  over `todos.Get()` writes a row per item, with `Class` for `done`. `If`
  evaluates both of its values, so the code that reads `s[0]` is guarded by an
  `if`, not by `If`.
- `lists_test.go`: the starting list, as the server renders it, and the
  handlers of the three buttons.

Read `docs/reactivity.md` (Structs and slices in state),
`docs/expressions.md` (Structs and slices) and `docs/structure.md`. After editing `app.templ`,
regenerate: `go run ./cmd/templstack generate examples/lists`.
