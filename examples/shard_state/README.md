# State inside a shard

A signal made with `State` inside a shard belongs to the shard's instance. The
server renders the shard again when an argument changes, and the counter
survives: the browser sends its value with each request and the component
starts it from there.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/shard_state
```

Try: press `Like` a few times, then change the name: the card greets the new
name and the likes stay. In the network tab the request to
`/_templstack/shard/shardstate.card` carries the counter in `signals`. Call it
by hand:

```sh
curl -X POST -H 'Content-Type: application/json' -H 'X-Templstack-Request: 1' \
  -d '{"instance":"1","args":[[0,"t","Ada"]],"signals":{"1:0":["i","3"]}}' \
  http://127.0.0.1:8080/_templstack/shard/shardstate.card
```

- `card.go`: the shard, `ui.NewShard1`.
- `app.templ`: the page makes `name` and places `card.Component(name)`; `Card`
  makes `likes` with `State` inside the shard and changes it in a handler.
- `shard_state_test.go`: the starting state, a render again with a counter the
  browser sent, and the values the server ignores or refuses.

State made inside a shard travels with every request, so it must stay small;
the limits are in `docs/shards.md` (Limits today). Read `docs/shardstate.md`
(State inside a shard). After editing, regenerate:
`go run ./cmd/templstack generate examples/shard_state`.
