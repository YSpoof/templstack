# Window events

`on.Window` and `on.Document` bind a handler to the window or the document
instead of the element it is spread on: a key pressed anywhere, the browser
going offline, the tab being hidden. The listener lives as long as that
element's part of the page. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/window_events
```

Try: press keys anywhere on the page and read the last one; switch to another
tab and back, and the count of changes grows; in the browser's developer tools
set the network to offline and back. The server cannot know whether the browser
is online, so the page starts online.

- `app.templ`: the page `WindowEvents`. `on.Window(on.KeyDown(...))` with
  `e.Key()`, `on.Window(on.Offline(...))` and `on.Online`, and
  `on.Document(on.VisibilityChange(...))`, which fires on the document only.
- `window_events_test.go`: the starting state, and one marker per handler on the
  section, each naming its target (window or document) and its event.

Read `docs/reactivity.md` (Window and document events). After editing
`app.templ`, regenerate: `go run ./cmd/templstack generate examples/window_events`.
