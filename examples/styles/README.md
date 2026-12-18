# Styles

Tailwind CSS without Node: `styles/app.css` is the entry, `templstack generate`
builds one stylesheet with the standalone compiler and commits it beside the
sources, and the default document, which writes `@ui.Styles()` in its head,
links it.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/styles
```

Try: press `frame`; the box gets a border whose colour is an arbitrary value,
`border-[#e8590c]`, a class the compiler found in `app.templ` as text. View the
source: the head links `/_templstack/styles-HASH.css` before the runtime. Add a
class to `app.templ`, say `text-red-600` on the heading, and regenerate: the
stylesheet changes, and so does its name.

- `styles/app.css`: the entry; it scans the `.templ` and `.go` files.
- `app.templ`: the page, in the default document, which links the stylesheet
  before the scripts, and `Class` toggling a class with a signal.
- `styles_templstack.css`, `styles_templstack.go`: generated: the stylesheet
  and the file that embeds and registers it. Commit both: a clone builds with
  `go build` alone, with no compiler and no network.
- `styles_test.go`: the page links the stylesheet; the file holds the rules of
  the classes the page uses and is cached for good.

The first `templstack generate` that needs the compiler downloads the pinned
release (about 100 MB) into the user cache; `TEMPLSTACK_TAILWIND` names an
installed one instead.

Read `docs/styles.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/styles`.
