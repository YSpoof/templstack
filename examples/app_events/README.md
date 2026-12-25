# Events of the application

Two ways to tell the page that something happened, with no state shared
between the one who tells and the one who listens: a procedure emits an event
with `cx.Emit`, which the browser dispatches on the window when the answer
arrives, and a handler dispatches one with `Dispatch`, which bubbles from its
element to the elements around it.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/app_events
```

Try: write a note and press `Save`: the toast reads `saved: ` and the note,
sent by the server in the `X-Templstack-Emit` header of the answer (network
tab); a note over 40 characters is cut, since the detail of an
event a server sends (`cx.Emit`, `ui.Emit`) is one text of at most 256 bytes.
Press `red` and `blue`: the list around the buttons hears the event and shows
the colour.

A name holds `-`, `:` or `.` (`app:toast`, `cart-changed`), does not start
with `templstack:` and is at most 64 bytes, so it is never a standard event.
The generator checks the name of a `Dispatch` and refuses the page otherwise;
a procedure that emits a refused name fails with a 500.

- `save.go`: the procedure, which calls `cx.Emit("app:toast", ...)`.
- `app.templ`: `on.Window(on.Event("app:toast", ...))` on the body reads the
  toast with `e.Detail()`; `Dispatch("colour:picked", ...)` in the buttons'
  handlers reaches `on.Event("colour:picked", ...)` on the list.
- `app_events_test.go`: the two listeners in the page, and the event in the
  `X-Templstack-Emit` header, cut and escaped.

Read `docs/server.md` (Events for the page) and `docs/handlers.md` (Events of
the application). After editing, regenerate:
`go run ./cmd/templstack generate examples/app_events`.
