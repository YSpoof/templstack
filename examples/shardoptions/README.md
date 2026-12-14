# Shard options

When a shard asks the server: a search that waits for a pause in typing, a
clock the server renders again every second, and a part far down the page
that loads only when it is scrolled near.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/shardoptions
```

Try: type `gopher` quickly into the search; the list follows once you stop,
and the network tab shows one `POST` to `/_templstack/shard/shardoptions.results`
for the burst, while "waiting…" shows from the first key. Watch the clock count
up; switch to another tab for a while and back: no requests while it was
hidden, one when it shows. Scroll down: the comments load when their
placeholder comes near, not before.

- `shards.go`: the three shards. `ui.Debounce(300*time.Millisecond)` and
  `ui.Every(time.Second)` are options after the component of `ui.NewShard1`
  and `ui.NewShard0`; the third has none.
- `app.templ`: the page places `results` and `clock` with `Component` and the
  comments with `comments.Lazy(Placeholder())`. The one style attribute makes
  room above the lazy part.
- `shardoptions_test.go`: the options travel as words of the shards'
  comments (`debounce=300`, `every=1000`, `lazy`); each shard answers its
  request.
- `shardoptions_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`):
  headless Chrome loads the page and prints the document once it settled;
  the clock was rendered again by its polls. No test script runs in the page.

Read `docs/shards.md` (When a shard asks: debounce, polling, lazy loading).
After editing, regenerate: `go run ./cmd/templstack generate examples/shardoptions`.
