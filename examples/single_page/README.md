# A single page

One page served with `ui.Page`, with no route tree: no file-based routes, no
layout, no generated `Handler()`. The program mounts the framework's browser
files and the page on a `http.ServeMux` itself. The page reads the request
(`?name=`) and has one signal.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/single_page
```

Try: open `/?name=Ada`; press `+1`. Open `/other`: the mux answers a plain
404, as there is no error page. View the page's source: the script element
that loads `/_templstack/runtime-HASH/runtime.js`, which `ui.Assets()` serves.

- `page.templ`: the component `Hello`, which writes the whole document with
  `@ui.Scripts()` in its head. It is not named `app.templ`: that file marks
  the root of a route tree.
- `handler.go`: `Handler()`, written by hand: `ui.Assets()` at `ui.AssetsPath`
  and `ui.Page` at `GET /{$}`.
- `single_page_test.go`: the page with and without a name, the escaping of the
  name, the header and files the runtime needs, and the other paths.

Read `docs/templates.md` (Serving a page). After editing `page.templ`,
regenerate: `go run ./cmd/templstack generate examples/single_page`.
