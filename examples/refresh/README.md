# Refresh

When the data a shard shows changed on the server, say so: a procedure names
the shard in its answer with `cx.Refresh`, and a handler asks with
`x.Refresh()`. The browser then renders every instance of the shard again, with
no counted-up signal passed just to trigger it.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/refresh
```

Try: add an entry: the call's answer carries `X-Templstack-Refresh:
refresh.list` (network tab), followed by one `POST` to
`/_templstack/shard/refresh.list`. Tick an entry: the handler calls
`toggle`, then `list.Refresh()`, and the same request follows. Add an empty
title: the procedure refuses and refreshes nothing. Open the page in two
tabs: the other tab shows a change on its next refresh, not before; the server
does not push.

- `tasks.go`: the entries, kept in memory and capped; the procedures `add`,
  which calls `cx.Refresh(list)`, and `toggle`; the shard `list`. It is
  assigned in `init` because its own handlers refresh it, which would
  otherwise be an initialization cycle.
- `app.templ`: `Todos`, the page with the field and `@list.Component()`;
  `List`, the shard's component, whose checkbox calls `toggle` and then
  `list.Refresh()`.
- `refresh_test.go`: the answer of each procedure with its header, the shard's
  request on the wire, the cap.

Read `docs/shards.md` (Rendering again on request). After editing, regenerate:
`go run ./cmd/templstack generate examples/refresh`.
