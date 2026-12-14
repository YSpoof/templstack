# Attributes

An attribute that reads state follows it in the browser. This page shows the
kinds: a boolean attribute (`hidden?=`, `disabled?=`), a text one chosen with
`If`, an SVG one, and a URL one, whose value the framework checks. One page, no
layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/attributes
```

Try: press `Show the feature list` and watch `aria-expanded` and `hidden`
change in the inspector; press `Zoom` and `Whole`, the drawing's `viewBox`
follows and each button is disabled while it has nothing to do; press `Large`
and watch `src`. The pictures are not served: the page writes the attributes,
and the image shows its alternative text. View the page's source: the server
rendered the same values the browser starts from.

- `app.templ`: the page `Attributes`. `Details` has `hidden?={ !open.Get() }`
  and `aria-expanded={ If(...) }`; `Zoom` a reactive `viewBox`; `Picture` a
  reactive `src` inside a `picture` whose `srcset` is written once.
- `attributes_test.go`: the starting attributes, the marker that names
  `viewBox` with its capital B, and the sources that `Picture` writes or
  refuses (`javascript:` becomes `#`).

Read `docs/templates.md` (Reactive text and attributes). After editing
`app.templ`, regenerate: `go run ./cmd/templstack generate examples/attributes`.
