# Universal

Pages that the server renders on their first load and the browser renders
on the navigations to them, from the same templates, with the same markup:
a list and a detail page that use most of what a page's view can hold.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/universal
```

Try: open a product, go back, and open it again: from the second time on,
the browser renders each page itself (one `POST` in the network tab, and
one request for the stock on the detail page), and the title changes with
it. On the list, Pick marks a row and changes the URL alone; Next page asks
for the next page of the list, without a navigation; Add asks once, and the
call's answer carries the list. On a product, Edit the name focuses the
field; typing changes the preview; going back with unsaved changes asks
first; Save writes them, and the heading follows.

- `main.go`: turns on the navigations the browser renders,
  `ui.ServerNavigation(false)` (experimental, off by default), and serves the
  tree.
- `app.templ`: the root layout; the list, `/`: `Query` for the page and the
  selected row, the title from the shop's resource (`store.Shop`) in
  `ui.Head`, a block over the list's resource read in an `if`'s initializer,
  rows as `kit.Card` with children and a `templ.Attributes` literal, a
  `{{ }}` statement in a three-clause `for`, `class={ templ.KV(...) }` over
  URL state, `format.Money` and `format.Date` cells, an adder that calls
  `store.Add`. The title does not read the page's listing: a key read in a
  `{{ }}` statement is a render key, whose links are navigations
  (`docs/urlstate.md`, "Render keys"), and Next page would no longer ask for
  the list alone.
- `items/item.templ`: the detail page, `/items/{id}`: a route parameter, a
  `Ref` focused by a button, `Derived` values, an editor bound field by field
  to a struct state (`BindField`) with a leave guard (`ConfirmLeave`), Save
  calling `store.Save`, and the stock, a deferred island (`stock.Defer`),
  the shard of `items/data.go`.
- `kit/card.templ`: the card, a component of another package of the tree.
- `store/store.go`: the products, in memory and bounded (anyone can call
  `store.Add`, so a full store drops its oldest product), their resources
  and the procedures, which declare with `ui.Refreshes` the resources their
  answers carry.
- `universal_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`): in
  headless Chrome, each navigation rendered by the browser with one request
  and one shard request for the island, the title, the ref's focus, the
  derived preview, the guard clean and dirty, the pager, and the calls whose
  answers carry the list. Its Chrome client is `cdp_e2e_test.go`.
- `leaveguard_e2e_test.go`: the detail page's leave guard, rendered by the
  browser: it holds a reload and asks before a navigation while the editor
  is dirty, and goes with its page.
- `store/store_test.go`: a draft that is too long saves nothing; the store
  keeps `MaxProducts` products at most.
- `differ_e2e_test.go`: both pages look the same whether the server or the
  browser renders a navigation to them (`TEMPLSTACK_DIFF=1`).

Read `docs/pageviews.md` (SSR and CSR). After editing, regenerate:
`go run ./cmd/templstack generate examples/universal`.
