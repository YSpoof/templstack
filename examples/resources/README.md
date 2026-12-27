# Resources

A **resource** is a named server function a template reads with `Get`
(`docs/resources.md`). This page's list comes from one: `listPosts`, read
in a `for` whose header follows the search box and the page number. The
server runs it while it renders the page and puts its result in the page;
the browser then asks for a new set only when the search or the page
changes, and renders the rows again from the answer. One page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/resources
```

Try:

- Search: type `notes` quickly; one request leaves 300 ms after the last
  keystroke (`ui.Debounce`), and `Loading…` shows meanwhile.
- `Next` and `Previous`: the list follows the page number with one request
  each, no page load.
- `show` on a row: the handler reads `postDetail.Get(ctx, p.ID)`, which waits
  for the server, and writes the post's body below the list.
- Add a post: the procedure calls `cx.Refresh(listPosts)` and declares the
  list with `ui.Refreshes(listPosts)`, so the call carries the set the page
  shows and its answer the new rows: one request, the call, and the post is
  at the top of the first page (`docs/singleflight.md`).
- Search `flaky`: the resource fails every other time. The list keeps its
  rows, `Failed()` shows, and `Retry` (`Refresh()`) asks again.

View the page's source: the signal table at its end carries the first set
of `posts.list` (member `r`), with only `ID` and `Title` per row, never a
post's staff note. The post count above the list is read in a `{{ }}`
statement, by the server alone: it is not in the page.

- `posts.go`: the store, in memory and bounded (anyone can call `addPost`,
  so a full store drops its oldest post), the resources `listPosts`,
  `postDetail` and `countPosts`, and the procedure `addPost`. `PostRow` is a
  view type.
- `app.templ`: the page.
- `resources_test.go`: the page and the endpoint with `ui/uitest`
  (`Embedded`, `Client.Resource`), and the store's bound.
- `resources_e2e_test.go`: Chrome, counting the requests
  (`scripts/e2e.sh -run 'SearchAndPages|AddRefreshes|FailureAndRetry'`).
- `views_test.go`: the page names its view's module in development only;
  `views_e2e_test.go`: in Chrome, the development check of the view against
  the server's region, silent when they agree, reported once when they
  differ, absent in production.

Regenerate the Go after a change of `app.templ`:

```sh
scripts/capped.sh go run ./cmd/templstack generate examples/resources
```
