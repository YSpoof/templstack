# Element references

Some acts have no state to set: moving the focus, opening a `<dialog>` as a
modal. A reference names an element, and a handler calls one of its methods.
One page: a field that a button focuses and selects, a dialog, and a second
dialog in a shard that gives the focus back to a button of another shard.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/refs
```

Try: press `Edit`: the field has the focus and its text is selected. Press
`Open the dialog`: it opens as a modal, the focus stays inside it and the page
behind cannot be clicked. Type a name in the field first and the dialog greets
it. `Close` and Escape both close it and `Open` follows.

Press `Load`: the address gets `?dialog=true` and the second dialog opens.
Back closes it, Forward opens it again, and the focus comes back to `Load`
each time it closes, also when Forward opened it or `Load again` rendered the
button's shard again: `Load` never had the focus then, or is a new button.

- `app.templ`: `Ref(ctx)` makes a reference, `Attr()` spread on an element
  names it, `Focus`, `Select`, `ShowModal` and `Close` act on it in a handler;
  `on.Close` runs when the dialog closes, Escape included.
- `app.templ`, `Loader` and `Notice`: two shards; the dialog's open state is
  URL state (`Query`), and its `on.Close` calls
  `ElementByID("loadButton").Focus()`, the button of the other shard.
- `shards.go`: the two shards and the count of the loader's renders.
- `refs_test.go`: the numbers of the refs on the elements and in the handlers.
- `refs_e2e_test.go`: the focus back to `Load` in headless Chrome, after Back,
  Forward then Escape, and a render again of its shard.

Read `docs/refs.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/refs`.
