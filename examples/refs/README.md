# Element references

Some acts have no state to set: moving the focus, opening a `<dialog>` as a
modal. A reference names an element, and a handler calls one of its methods.
One page: a field that a button focuses and selects, and a dialog.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/refs
```

Try: press `Edit`: the field has the focus and its text is selected. Press
`Open the dialog`: it opens as a modal, the focus stays inside it and the page
behind cannot be clicked. Type a name in the field first and the dialog greets
it. `Close` and Escape both close it and `Open` follows.

- `app.templ`: `Ref(ctx)` makes a reference, `Attr()` spread on an element
  names it, `Focus`, `Select`, `ShowModal` and `Close` act on it in a handler;
  `on.Close` runs when the dialog closes, Escape included.
- `refs_test.go`: the numbers of the refs on the elements and in the handlers.

Read `docs/reactivity.md` (Element references). After editing, regenerate:
`go run ./cmd/templstack generate examples/refs`.
