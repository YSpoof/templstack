# Development signals

`@debug.Signals()`, written in the root layout, lists the page's signals and derived values with their
current values, kept up to date, for as long as you develop. Outside
development mode it writes nothing, so it can stay in a template.

Run it from the repository's root with development mode on, and open
<http://127.0.0.1:8080>:

```sh
TEMPLSTACK_DEV=1 scripts/capped.sh go run ./examples/dev_signals
```

Try: under the text a list shows `ID TYPE = VALUE` for each signal and the
derived value; press `+ 1` and type a name and watch the lines change. Run it
again without `TEMPLSTACK_DEV=1`: no list, and view the source: nothing of it
is there. (`templstack dev` sets the variable for you: run
`go run ../../cmd/templstack dev` in this directory.)

- `app.templ`: two signals and a derived value; the page holds no development
  code.
- `layout.templ`: the root layout, the document, with `@debug.Signals()` at
  the end of the body: a development aid is written once, in the layout, and
  lists the signals of the page shown.
- `dev_signals_test.go`: the page with and without development mode. The mode
  is read once at start, so the test runs itself again in a process with
  `TEMPLSTACK_DEV` set to `1` and to `0`; without it the page has no list, no
  mention of debug, and the development stream answers 404.
- `dev_signals_e2e_test.go`: in Chrome, in development mode, the list shows
  the page's signals after the document load, a click and a navigation in
  place, rendered by the server and by the browser.

Read `docs/dev.md` (Seeing the page's state). After
editing, regenerate: `go run ./cmd/templstack generate examples/dev_signals`.
