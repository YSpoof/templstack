# Deferred shards

A slow part need not hold the page: the page is sent at once with a fallback,
and the browser then asks for the slow part, a shard, and puts it in place.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/deferred
```

Try: reload and watch "Loading the report…" turn into the table half a second
later; the network tab shows the page, then a `POST` to
`/_templstack/shard/deferred.report`. Turn JavaScript off: the fallback stays,
so write it to stand on its own.

- `report.go`: the shard, `ui.NewShard0`, and the slow data behind it.
- `app.templ`: the page places it with `report.Defer(Loading())`; `Report` is
  the shard's component, `Loading` the fallback.
- `deferred_test.go`: the page holds the fallback; the shard's request
  answers the table.
- `deferred_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`): headless
  Chrome loads the page and prints the document once it settled; the table
  replaced the fallback. No test script runs in the page.

Read `docs/shards.md` (Deferred shards). After editing, regenerate:
`go run ./cmd/templstack generate examples/deferred`.
