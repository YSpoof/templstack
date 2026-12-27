# Gate measurement

The baseline of the page view gates: what a navigation in place costs today,
and what the page's data alone costs, on pages written as a page that would
qualify for a view is written, beside the page data request of the same
pages.

## Pages

A layout with a small nav, and:

- `/rows/{n}`: a counter and a keyed `for` over the resource `rows.list(n)`,
  n rows of `data.RowView` (id, title, author, date text, count, flag, two
  tags), each a link, four spans, a time, a conditional class and a
  conditional element, close to the client rendering spike's rich row;
- `/item/{id}`: a dozen fields of `rows.item(id)` and a paragraph;
- `/small`: one resource value and static text.

Everything the region shows comes from route parameters and resource results;
no shard, no form, no read of the request in a template. The views hold only
what the pages show.

## Measures

Bytes (`measure_test.go`), through the server's handler: the document answer
and the navigation answer (the request the runtime sends for a navigation in
place: `X-Templstack-Navigate: 1`, as the test client forms it, with the
`Sec-Fetch-*` headers a browser adds), raw and gzip level 6. The navigation
answer is cut into head (up to `<body>`), page region (its comments
included), the embedded signal table (`<!--ts= ...-->`) and the frame (the
rest: the layout's body). The `r` member of the table, the resource results
as embedded today, is the closest existing proxy for a data answer.

Server time: `BenchmarkNavigate` (the navigation request), `BenchmarkResource`
(`POST /_templstack/resource/rows.list`, the resource endpoint alone: what
producing the data costs, the lower bound of a data request),
`BenchmarkData` (the page data request, `POST` to the page's URL with
`X-Templstack-Data: 1` and the one read the page makes, as
`uitest.PageData` forms it, turned on with `ui.ServerNavigation(false)` for
the run) and `BenchmarkFrame` (the navigation of `/`:
the layouts around a region that holds a heading). All send a copy of the
request the test client made, to a discarding `ResponseWriter` (with
`Flush`).

The data answer leaves the frame out: a later stage, where the browser
renders the region, must also learn whether its layouts are current. The
report's "data + frame check (estimate)" adds `BenchmarkFrame`'s time to the
data request's: what a data request that also renders the layouts around an
empty region and computes the frame digest would cost, without that request
being built.

## Run

```sh
TEMPLSTACK_GATE=1 PKGS=./internal/gate/... CAP_TIMEOUT=2400 \
	nice -n 19 ionice -c3 scripts/test.sh -run TestGateReport -v -count=1
```

`TestGateReport` prints one table: a column per page; bytes, ratios, and the
best of five runs of each benchmark (ns/op, allocations). The machine is
shared: run it twice and compare, and note the load average. The benchmarks
alone: `scripts/capped.sh nice -n 19 go test -run '^$' -bench . -benchmem ./internal/gate/`.

## Gates

- The data answer at least 2x smaller in gzip than the navigation answer on
  `/rows/500`. `TestByteGate` holds this one on every run; the two of time
  below are read from the report, which no run of the tests checks.
- Server CPU per navigation at least 2x lower (`BenchmarkData` against
  `BenchmarkNavigate`).
- An uncached navigation no slower.

The route tree lives in `internal/gate`, not under `internal/perf`: a tree has
one root, so it cannot sit inside the perf tree, and the project's generate
command names it.
