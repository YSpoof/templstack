# Shards

A shard is a part of the page that the server renders again when a signal it
takes changes: the browser sends the current values and updates the content in
place. One shard is placed twice here, with a signal and a plain argument.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/shards
```

Try: type `go`, then `gol`: both lists change, the first holds at most five
words, the second two. Each request takes 400 ms, and `searching…` shows while
it runs (`Pending()`). Type `fail`: the server answers 502, the lists keep
their last content and `status 502` shows (`Failed()`); the next change tries
again. In the network tab each change sends one `POST` per instance to
`/_templstack/shard/shards.results`. Call it by hand:

```sh
curl -X POST -H 'Content-Type: application/json' -H 'X-Templstack-Request: 1' \
  -d '{"instance":"1","args":[[0,"t","gol"],"5"],"signals":{}}' \
  http://127.0.0.1:8080/_templstack/shard/shards.results
```

- `search.go`: the shard, `ui.NewShard2` with the component `Results`; the
  data behind it, and the slow part.
- `app.templ`: the page places `results.Component(query, 5)` and
  `results.Component(query, 2)`, each in an element of its own; `Results` is
  the component, `query` a `Signal[string]` and `limit` a plain `int`;
  `results.Pending()` and `results.Failed()` are read like state.
- `shards_test.go`: the page with both instances and their arguments, the
  request on the wire, the clamped limit and the failure.

The arguments of a request come from the visitor: `limit` is clamped in the
component. Read `docs/shards.md` (Declaring and placing, Parameters, Request
state, The request on the wire). After editing, regenerate:
`go run ./cmd/templstack generate examples/shards`.
