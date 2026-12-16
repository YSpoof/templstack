# Navigation

How one page reaches another: a plain link is followed in place, without a new
document; a link under `data-templstack-reload` loads one; `ui.Go`,
`ui.Replace` and `ui.Back` navigate from a handler.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/navigation
```

Try, with the network tab of the browser open: follow "A link": the address
changes and a `fetch` runs, no document loads. Go back and follow the link
under `data-templstack-reload`: a document loads. `ui.Go` adds a history entry
as the link does; `ui.Replace` replaces `/` in the history, so on `/about`
`ui.Back` leaves the example; after `ui.Go`, it returns to `/`. Turn JavaScript
off: the links still work, the buttons do not.

- `app.templ`: the layout, and `Home` with the four ways. `on.Click` runs
  `ui.Go(...)` and `ui.Replace(...)` in the browser.
- `about.templ`: `About`, with `ui.Back()`.
- `navigation_test.go`: what the pages write for each way, what lets the
  browser show them in place (the page list, the page header, one head digest),
  and that `ui.Go`, `ui.Replace` and `ui.Back` panic on the server.

Read `docs/navigation.md` (Client navigation) and `docs/redirects.md`. After editing,
regenerate: `go run ./cmd/templstack generate examples/navigation`.
