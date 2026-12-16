# Error hook

`ui.OnError` hands the application every failure the framework logs: here a
hook keeps the last twenty in memory and a page lists them. The visitor of a
failure still gets the status and nothing of the error.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/error_hook
```

Try: open `/broken` (500), `/refused` (403) and `/nowhere` (404), press the
button that calls a procedure that panics (`status 500` shows under it), then
open `/failures`: the page and the procedure are listed with their kind, name,
status and error, the newest first; the chosen 403 and the unknown path are
not, as they are answers of the application.

| File | Role |
| --- | --- |
| `recent.go` | the hook `remember`, registered in `init` with `ui.OnError`, and the last failures |
| `app.templ` | `Layout`, `Home` with the links and the procedure's button, the error page `Problem(status int)` |
| `failures.templ` | `/failures`: the list, without the stack |
| `broken.go` | a page whose render fails: 500, the error goes to the log and the hook |
| `explode.go` | the procedure `errorhook.explode`, which panics |
| `refused.templ` | `@ui.Fail(http.StatusForbidden)`: a chosen status, not reported |

`error_hook_test.go` requests each page, calls the procedure and reads
`/failures`.

The hook runs after the answer, in the request's goroutine: keep it fast, as
this one is (a lock and an append); an error tracker's client queues and
sends on its own. For a panic the error's text holds the stack, which names
the server's files: the page shows the panic's value instead. A real
application keeps such a page behind a guard (`examples/middleware`).

Read `docs/server.md` (When something fails). After editing, regenerate:
`go run ./cmd/templstack generate examples/error_hook`.
