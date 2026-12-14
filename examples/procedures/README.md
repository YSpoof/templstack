# Procedures

A procedure is a server function that a handler in the browser calls, with no
API to define: the page sends a name, the server answers a greeting.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/procedures
```

Try: press `Greet` with an empty field, then with your name; watch the request
to `/_templstack/call/procedures.greet` in the browser's network tab. Stop the
server and press `Greet`: the failure shows as `network`. Call it by hand:

```sh
curl -X POST -H 'Content-Type: application/json' -H 'X-Templstack-Request: 1' \
  -d '["Ada"]' http://127.0.0.1:8080/_templstack/call/procedures.greet
```

- `greet.go`: the procedure, declared at package level with `ui.NewProc1`; it
  checks its argument, which comes from the visitor.
- `app.templ`: `greet.Call(...)` in a click handler; `greet.Pending()` disables
  the button during a call, `greet.Failed()` names the last failure.
- `procedures_test.go`: the call on the wire, and the requests the framework
  refuses before `greet` runs.

Read `docs/server.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/procedures`.
