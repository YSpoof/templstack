# Marks

The runtime marks the page while it changes, and CSS shows the marks: no
script. `data-templstack-pending` is on the link being followed in place, and
on the `html` element once a navigation has lasted 200 ms; `aria-current="page"`
is on every link to the page on screen.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/marks
```

Try: the link to the page you are on is bold. Follow "A slow page": the link
fades at once, and a bar runs at the top of the window after 200 ms, until the
page, which takes a second, is shown. Follow "A section", then the link on its
page: "A section" stays bold on `/section/inner`, since its link is in
`data-templstack-current="prefix"` mode, current on its page and every page
below it by whole segments; the other links are exact, the default. `off`
marks nothing. Look at the page's source: the server wrote none of the marks.

- `app.templ`: the layout, with the CSS of the three marks and the navigation;
  `Home`.
- `slow.go`, `slowpage.templ`: the page `/slow`, a Go page function that
  sleeps for a second before it returns the component.
- `section/`: two pages, `/section` and `/section/inner`.
- `marks_test.go`: the server writes the CSS and the mode, and no mark; the
  slow page is slow.
- `marks_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`): headless
  Chrome loads three pages and prints the document once it settled; the links
  to the page on screen are marked, the others are not. The pending marks need
  a click, so they are not tested here.

Read `docs/navigation.md` (Loading and current-page marks). After editing,
regenerate: `go run ./cmd/templstack generate examples/marks`.
