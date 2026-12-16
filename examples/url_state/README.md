# URL state

`Query` declares a signal that lives in the URL's query: here the search term
`q` and the page number `page`; `QueryFlag` one that is true while the query
holds its key, whatever its value: here `add`, which opens a dialog. The
server renders the state the URL names, the browser writes changes back to the
address, and back and forward set them again.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/url_state
```

Try: type "a": 300 ms after the last key the address becomes `/?q=a`, without a
new history entry, and the results render again. Follow the pager's "2": the
address is `/?q=a&page=2` and an entry was added, with no request for the page
in the network tab (only the shard's). Go back and forward: the term and the
page follow the address. Reload, or open the address in another tab: the same
state. Try `/?page=x` or `/?page=02`: page 1, never an error. Follow "Suggest
a fruit": the address is `/?add=` and the dialog opens, without a request for
the page. Close it (the button or Escape): `add` leaves the address. Open
`/?add=` or `/?add=1` directly: the dialog is open.

- `app.templ`: `Search`, the page, which declares `q` and `page` and passes
  them to the shard, and declares `add`, which an effect follows to open and
  close the dialog.
- `results.templ`: `Results`, the shard with one page of matches and the pager;
  `pageURL`, the pager's addresses.
- `search.go`: the shard's registration, the words and the search.
- `url_state_test.go`: the state each address renders, and the binding to the
  URL the page's signals carry.

Its browser test is `browser/e2e/urlstateflag_e2e_test.go` for the dialog;
the rest of the address follows only with input.

Read `docs/urlstate.md` and `docs/navigation.md` ("URL state"). After editing, regenerate: `go run ./cmd/templstack generate
examples/url_state`.
