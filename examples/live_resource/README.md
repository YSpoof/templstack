# Live resource

A **live resource** is a resource registered with `ui.Live()`
(`docs/resources.md`, Live): data that changes on the server, shown where
the browser renders it. This page shows one count, read from `counter`; the
`Add one` button calls the procedure `increment`, which adds one, calls
`ui.Invalidate(counter)` and `cx.Refresh(counter)`, and declares
`ui.Refreshes(counter)`. Every other open page that shows the count then
asks again for it: one resource request per page, no page load. The page
that clicked asks nothing: the call's answer carries the new count with the
generation of the invalidation, so its frame is no news there
(`docs/singleflight.md`, Resources). The frame on the live connection names
the resource and a generation, never the count.

Run it from the repository's root and open <http://127.0.0.1:8080> in two
windows:

```sh
scripts/capped.sh go run ./examples/live_resource
```

Try:

- Press `Add one` in one window: both show the new count. In the browser's
  network panel the other window made one request to
  `/_templstack/resource/counter.value`, the clicking one none, and none
  while nothing changes.
- Hide a window (minimize it), add in the other, show it again: it
  connects again, lists the generation it holds, and asks once.

- `counter.go`: the count, the live resource `counter` and the procedure
  `increment`.
- `app.templ`: the page.
- `live_resource_test.go`: the page and the endpoint with `ui/uitest`.
- `live_resource_e2e_test.go`: two windows of one Chrome, counting the
  requests (`scripts/e2e.sh -run LiveResource`).

Regenerate the Go after a change of `app.templ`:

```sh
scripts/capped.sh go run ./cmd/templstack generate examples/live_resource
```
