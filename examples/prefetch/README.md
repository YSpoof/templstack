# Prefetch

A page can be fetched before its link is clicked, so the click shows it at
once. By default a link is fetched when the mouse button goes down on it:
`data-templstack-preload` on a link, or on any ancestor of it, chooses an
earlier moment (`hover`, `visible`) or none (`off`).

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/prefetch
```

Try, with the network tab of the browser open and the filter on `Fetch/XHR`:
`/pages/visible` is requested by itself, shortly after the page is shown, with
no input. Rest the pointer on "hover" for a moment: `/pages/hover` is
requested. Nothing is requested for "off", which sits in the same section as
"visible", or for "plain". Then click "hover": the page shows without a new
request. A request that prefetches is the one a click makes, so a page must be
safe to fetch (`GET`).

- `app.templ`: the layout and `Home`, with a link for each value: `hover`,
  `visible` (on the section around two links) and `off`, which wins over an
  ancestor.
- `pages/page.templ`: `Page(name string)`, the destination of every link.
- `prefetch_test.go`: what the page writes on each link, and that every
  destination is a page.

No browser test: the one thing that shows without input, the request for the
visible link, is not in the document, and headless Chrome's `--dump-dom` ends
before the viewport observer reliably runs.

Read `docs/navigation.md` (the paragraphs on prefetch). After editing,
regenerate: `go run ./cmd/templstack generate examples/prefetch`.
