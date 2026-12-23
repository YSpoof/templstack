# Page modes

A page is rendered by the server on its first load and by the browser on
the navigations to it (SSR and CSR), unless its `//templstack:page` says
otherwise: `csr=false` loads no runtime at all (HTML, links and plain forms),
`ssr=false` has the browser render the first load too.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/page_modes
```

Try: on Home, follow "Next page": the list and the summary island follow the
URL's `page`, without a page load. Go to About and back to Home: the second
time the browser renders Home itself (one `POST /` in the network tab, then
one request for the island), and the title changes with it. Open Plain: a
document load, no script at all; its form sends a GET. Open Tool: the first
answer holds the menu and an empty page; the browser asks for the page's
data once and renders it. Open List and type in the menu's Filter box: the
list follows, and `?q=` in the address; Clear empties the box. Open Report and
type in its own box: its title and list are computed when the page renders, so
each pause renders the page again (one `POST /report`), while the box keeps
its focus and the counter its value. The menu's Filter box does the same: the
layout shows that text through the box alone, so it stays on screen and the
page region is rendered again under it. On every page
the box shows the address's `?q=`, and Plain's form shows it too.

- `main.go`: turns on the navigations the browser renders,
  `ui.ServerNavigation(false)` (experimental, off by default), and serves the
  tree.
- `app.templ`: the layout, the same on every page and with no handler, with
  a search box bound to `?q=` through the handle `search` and a note box
  bound to the snapshot handle `note`; Home,
  with `ui.Head`, a pager on `Query` over a resource and an island,
  `summary.Defer(page, Loading())`.
- `about.templ`: About, a default page with a title and a description; it
  shows the layout's note, `note.Use(ctx)`.
- `plain.templ`: `//templstack:page csr=false`, a page without the runtime;
  its `q` is the layout's, `search.Use(ctx)`.
- `list.templ`: List, the fruits that hold the layout's search text: one
  signal of `?q=` for the layout and the page, `rx.NewQueryState` and its
  `Use(ctx)` in each (`docs/urlstate.md`, "One key for a layout and its
  pages"); it shows the layout's note too.
- `report.templ`: Report, which reads the layout's search text and a key of
  its own in a `{{ }}` statement, for its title and its list: both are render
  keys there, and typing renders the page again (`docs/urlstatewrites.md`, "Writing a render key").
- `tool.templ`: `//templstack:page ssr=false`, a page the browser renders on
  its first load; it shows the layout's search text, `search.Use(ctx)`.
- `data.go`: the list's resource, the tool's resource, the island's shard
  and the handles `search` and `note`.
- `page_modes_test.go`: what the server answers for each mode.
- `page_modes_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`): in
  headless Chrome, a navigation the browser renders with its title and one
  shard request, the plain page loaded as a document without scripts, the
  tool page rendered after one page data request with its URL fragment kept;
  `shared_e2e_test.go`, the layout's box and the list page as one signal
  across every way the list is reached, and the note as one snapshot across
  navigations in place, Back and Forward; `renderwrite_e2e_test.go`, typing
  into the boxes bound to Report's render keys.
- `differ_e2e_test.go`: the pages with a view look the same whether the
  server or the browser renders a navigation to them (`TEMPLSTACK_DIFF=1`).

Read `docs/pageviews.md` (SSR and CSR). After editing, regenerate:
`go run ./cmd/templstack generate examples/page_modes`.
