# Kept elements

`Keep()` keeps the visitor's version of an element when its shard renders
again: the whole element, or with `Keep("class")` only the attributes it
lists.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/keep
```

Try: type into the notes and open "More", then press the button: the count
goes up, the notes keep your text, "First rendered as number 1" and the open
state; nothing inside them is bound again. In the developer tools, change the
badge's class to `badge seen` and press the button: its text follows the new
render, its class stays `badge seen`, as a class set by a script that is not
the page's would.

- `panel.go`: the shard, `ui.NewShard0`, and its render count.
- `app.templ`: the page with the button (`panel.Refresh()`) and the shard;
  `Panel` marks the notes `{ Keep()... }` (the whole element, which needs an
  `id` or a `data-templstack-key`) and the badge `{ Keep("class")... }` (the
  list keeps `class`, `hidden`, `open`, `aria-*` and `data-*`; `templstack
  generate` refuses any other name). Both marks are in every answer too,
  which keeps them kept. Each carries the token of its render, so user HTML
  that writes `data-templstack-keep` itself keeps nothing.
- `keep_test.go`: the page and each answer carry the marks with a token; the count
  changes from one answer to the next.

Read `docs/shardstate.md` (Elements that keep the visitor's version) and
`docs/security.md` (Kept elements). After editing, regenerate:
`go run ./cmd/templstack generate examples/keep`.
