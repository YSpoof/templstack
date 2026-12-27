# Files

The application's own public files: a module that imports another, a
stylesheet with an image, the image itself. `ui.Files` serves them at
`/static/` beside the generated handler, and the page writes their addresses
with `URL`: `/static/HASH/app.js`, where HASH names the content of the whole
set, so the files are cached for a year and the module's `./util.js` and the
stylesheet's `url(logo.png)` resolve without rewriting a file.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/files
```

Try: the page says that `app.js` imported `./util.js`, and the image shows
twice, as an `img` and as the stylesheet's background. Open the network
tab and reload: the three files come from `/static/HASH/` and the browser's
cache, with no request. Edit `assets/static/app.css`, stop the program and
run it again: the page names another HASH, and the old address answers 404.
Under `templstack dev` the page writes `/static/app.css` and every answer is
revalidated.

- `assets/assets.go`: `Static`, the set over `static/` embedded with
  `//go:embed`, in a package of its own so that every page can import it.
- `main.go`: `app`, one `http.ServeMux` with the set at `/static/` and the
  generated `Handler()` at `/`.
- `app.templ`: Home, with `assets.Static.URL(...)` in `src` and `href`;
  its view renders them in the browser too (`docs/files.md`, "Files in
  blocks and views"). `about.templ`: About, which links back to Home.
- `layout.templ`: the document, with the stylesheet, the module and the
  elements the module writes, outside the pages.
- `files_test.go`: the addresses carry the hash and answer `immutable`,
  the plain address answers `no-cache`, the relative addresses resolve in
  the hashed directory, an address is a valid entry of `PublicFiles`.
- `files_e2e_test.go`: in Chrome the module ran and the image loaded.
- `filesbox_e2e_test.go`: in Chrome, an SVG or XML file of a set runs no
  script (`Content-Security-Policy: script-src 'none'`) in an object, an
  embed, an iframe or opened directly, and still works as an image, a
  background and a `<use>` reference.
- `navigation_e2e_test.go`: with navigations the browser renders turned
  on, Home's image and link carry the same addresses after one as after the
  document load, and the image answers 200.

Read `docs/files.md`. After editing a template, regenerate:
`go run ./cmd/templstack generate examples/files`.
