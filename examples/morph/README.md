# Updated in place

A shard's new content is not swapped in: the browser compares it with the page
and changes only what differs. The field you type in can sit inside the shard
that lists the results, and rows with a key keep their own fields while rows
are added or moved.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/morph
```

Try: type in a row's note field, then press `Add a row at the top` and
`Reverse`: the notes stay with their rows. Type in the filter field: the rows
are rendered again on the server at every key and the field keeps focus, caret
and text. Remove `data-templstack-key` from `app.templ` and try again: rows
match by position, and a note stays at its place while the row moves.

- `rows.go`: the shard, `ui.NewShard3`, and the rows' data, which come from
  signals, so the number added is clamped.
- `app.templ`: the page with the two buttons; `Rows` holds the search field,
  bound to `query`, and the rows, each `<li>` with `data-templstack-key`.
- `morph_test.go`: the page, the answers of the shard (filtered, added,
  reversed) with their keys, and the clamped count.

The update in place is the browser's, so the server test checks what makes it
possible: the field is in every answer and every row has its key. Read
`docs/shardstate.md` (Updated in place). After editing, regenerate:
`go run ./cmd/templstack generate examples/morph`.
