# daisyUI

daisyUI components, `btn`, `card`, `badge` and the rest, as class names, on
top of Tailwind CSS (`examples/styles`): the command `templstack daisyui` writes
the plugin, `styles/app.css` loads it, and `templstack generate` builds the
stylesheet.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/daisyui
```

Try: switch your system between light and dark: the theme follows, with no
code (`themes: light --default, dark --prefersdark`). To set the example up
again, or to update the plugin, run the command, which downloads two pinned
files and verifies both before it writes either, then regenerate:

```sh
go run ./cmd/templstack daisyui examples/daisyui
go run ./cmd/templstack generate examples/daisyui
```

- `styles/app.css`: the entry, with the `@plugin` lines the command printed.
- `styles/daisyui.mjs`, `styles/daisyui-theme.mjs`: the plugin files the
  command wrote, as the release ships them. Commit them; the entry scans only
  `.templ` and `.go` files, so they are never read for class names.
- `app.templ`: the page; the default document links the stylesheet before the runtime.
- `styles_templstack.css`, `styles_templstack.go`: generated: the stylesheet
  and the file that embeds and registers it. A clone builds with `go build`
  alone.
- `daisyui_test.go`: the page links the stylesheet; it holds the rules of the
  components the page uses and of both themes, and none of one it does not.

Careful with names: adding daisyUI to an application restyles elements whose
classes are called `btn`, `card`, `status`, `toggle`, `table` and so on;
`prefix: "d-";` in the `@plugin` block keeps your own.

Read `docs/styles.md` (daisyUI). Not covered here: a custom theme with
`daisyui-theme.mjs`.
