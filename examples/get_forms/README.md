# GET forms

A `<form>` with method GET (or none) whose action is a page is followed in
place, as a link is: its fields become the query, an entry is added, and the
page is shown without a document load. Two attributes change how links and
forms navigate: `data-templstack-replace` replaces the current history entry,
`data-templstack-noscroll` keeps the scroll position.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/get_forms
```

Try: search for "r": the address becomes `/?q=r`, the results are shown in
place, and Back returns to the search before. Scroll down and follow the
pager's "2": the next results are shown where the page was scrolled
(`data-templstack-noscroll` on the pager). Switch between the tabs "Search"
and "About" a few times, then go Back: the tabs added no entries
(`data-templstack-replace`). Reload on any address: the query decides the
results, so the page is the same.

- `app.templ`: the layout with the tabs, and `Home` with the form, the
  results and the pager. `q` and `page` are URL state (`Query`), so the
  browser renders the page as the server does.
- `about.templ`: `About`, the second tab.
- `words.go`: the words searched, the `search` resource (it clamps the page)
  and the pager's addresses.
- `get_forms_test.go`: what each address renders, and that both tabs are pages.

No browser test: forms and links show only with input.

Read `docs/navigation.md` (the sections "Replacing entries and keeping the
scroll position" and "GET forms"). After editing, regenerate:
`go run ./cmd/templstack generate examples/get_forms`.
