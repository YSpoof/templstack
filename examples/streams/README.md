# Streams

A stream sends several values over one call, and the page shows each as it
arrives, where a procedure answers once. The page types a prefix and the
words that start with it come in one by one, from a source that is slow.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/streams
```

Try: type `st`: the words appear a fifth of a second apart, `reading…` shows
while the stream runs (`feed.Pending()`) and `done` after it. Type another
letter while it runs: the stream under way is replaced, since a stream's
default policy is `ui.Latest`. Type `boom`: the function returns an error and
the page shows `stream failed` (`feed.Failed()`); the reason is in the
server's log only. The network tab shows one `POST` to
`/_templstack/stream/streams.feed`. Call it by hand:

```sh
curl -X POST -H 'Content-Type: application/json' -H 'X-Templstack-Request: 1' \
  -d '["stre"]' http://127.0.0.1:8080/_templstack/stream/streams.feed
```

Below, the server's clock runs as soon as the page shows, without a click:
a stream that stays open. Stop the server and start it again: the clock
stops, `reconnecting…` shows (`clock.Failed()`), and the page starts the
stream again within a few seconds.

- `words.go`: the stream, declared at package level with `ui.NewStream1`. It
  watches `cx` while it waits and returns when `send` fails, which is how it
  learns that the visitor went away or typed again.
- `app.templ`: `feed.Each(...)` in the input's handler adds each word to the
  state; the statements after it run when the stream has ended.
- `clock.go`: a stream declared with `ui.StreamLimits{Duration: ui.NoLimit,
  Values: ui.NoLimit}` and `ui.Restart`, which sends its first value at
  once. `app.templ` starts it with `on.Visible(..., on.Once)`.
- `streams_test.go`: the page, the frames on the wire (`["value", type,
  value]` one for each line, then `["end"]`), and the stream that fails
  (`["fail"]`). `clock_test.go`: the clock's first three values, read with
  `c.StreamFirst`, which cancels the stream after them.

Anyone who can load the page can open these streams, as many at once as
they like, and the clock has no limit of time or values: each one open holds
a connection and a goroutine until its reader goes. An application decides
in the function who may read a stream and counts the streams of a visitor
there, and caps connections per client at its server or proxy
(`docs/security.md`, Streams).

Read `docs/server.md` (Streams). After editing, regenerate:
`go run ./cmd/templstack generate examples/streams`.
