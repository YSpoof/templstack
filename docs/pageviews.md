# Page views (experimental)

The first stage of pages the browser could render from data. Nothing in
it changes what a production page sends or how a navigation works: it
exists to check, in development, that the browser would render a page as
the server does, and to measure whether rendering pages in the browser is
worth it.

## What exists

- **The page check.** `templstack generate` judges every page. A page gets
  a view when it has a page region (at least one layout, not `bare`), takes
  parameters of type `string`, `int` or `[]string`, carries no
  `//templstack:server` (`docs/routing.md`), and its body follows the rules
  of a block (`docs/structure.md`, "What a body may hold") plus three
  things: state declared at page level (`State`, `LiveState`), blocks of
  its own, and reads of resources and procedures (of any package: a
  package variable `var Items = shared.Items` and `shared.Items` itself
  are the same handle). A read is placed as in any render: a resource
  behind middleware the page's chain does not start with fails the page
  at render, as before, and is answered 400 in its data request.
  Everything it renders is then a function of its parameters, constants,
  state initials and resource results. `templstack generate -explain`
  lists every page with `view` or the first construct that stops it
  (`docs/reference.md`).
- **The view.** The page body as one browser function, written by the
  block builder. Registered from the page's generated `init`; served only
  in development, at `view-X.js` in the runtime directory.
- **The development check.** On the first load of a page with a view, the
  runtime renders the region with the view and reports the first
  difference in the console (`docs/dev.md`, "The check of a page's view").
- **The page data request.** A `POST` to the page's URL with
  `X-Templstack-Data: 1` and the reads the page makes, `[[NAME, ARGS],...]`,
  answers their results as the resource endpoint does, for a route-tree
  page with a view: a batch of endpoint calls behind the page's
  middleware, each read of a resource the page may read (400 otherwise:
  unknown, of another tree, or behind middleware the page's chain does
  not start with), each resource then behind its own middleware run
  against its endpoint's request, built from the request as it arrived,
  so it never answers a visitor what the endpoint would refuse them. It
  is off by default, and no runtime sends it yet: until the application
  calls `ui.ServerNavigation(false)` at start-up, for experiments and
  measurements, the header is ignored and such a `POST` is answered as
  without it (405 for a page without a form). `docs/securityanswers.md`
  lists its checks, and `uitest.PageData` sends it in tests, which turn
  it on and restore it (`docs/testing.md`).

Of the examples' 140 pages, 40 have a view (`templstack generate -explain
./examples`); most others have no page region (58: single-page demos that
write the document).

## What a view would publish

The open point to settle before views navigate. A resource read in `{{ }}`
(or any expression the page evaluates once) is read by the server alone
today: only what the template writes from it reaches the page
(`docs/resources.md`). In a view the read becomes a local of the view, and
every branch that depends on it is in the view's source:

```templ
{{ acct := account.Get(ctx) }}
if acct.Admin {
	<a href="/admin/x">Admin</a>
}
```

qualifies, and when views navigate the read's whole result travels as data
and the admin branch is in the module, for every visitor. `templstack
generate -explain` prints a note under each such page (`note: the view reads
R ...`); `examples/resources` (Posts, its count of posts) is the case. The
options: such a read stops the page; a warning at generate; or the
unread-field rule, today applied to followed reads only, applied to every
read of a view. Nothing is published in this stage.

## Middleware around the handler

The second open point. Middleware wrapped around a tree's `Handler()`,
outside the chains the framework runs, sees a data request at the page's
URL, once, and never in the form of the resource endpoint: a wrapper that
guards by path with exemptions (`/login` open, every other path signed in)
would let a data request to an exempt page reach resources that
`POST /_templstack/resource/NAME` refuses. Before `ui.ServerNavigation(false)`
such a wrapper must apply to a `POST` carrying `X-Templstack-Data: 1` the
rule it applies to `/_templstack/resource/`, or guard with the tree's own
middleware (`//templstack:middleware`), which the framework runs in the
endpoint's form for every read.

## Parameters

A view takes an `int` parameter as a BigInt and `[]string` as a list. When
the browser parses the URL itself (a later stage), it must parse as the
server does (sign, leading zeros, range) or leave the navigation to the
server.

## What a later stage would add

Navigations that fetch only the data and render with the view; the view
modules served in production; a navigation cache; a check that the
layouts on screen are still current (the data request renders no layout:
it would also render the layouts around an empty region and compare the
frame digest); reads whose arguments come from another read.

## The gates

Measured by `internal/gate` (`internal/gate/README.md`): pages written to
qualify, a navigation in place against the page data request of the same
page, best of five runs, on a shared machine (load average 3 to 7).

| Page | navigation gz | data gz | gz ratio | navigation µs | data µs | CPU ratio | data + frame check µs (estimate) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| rows 50 | 3411 | 1254 | 2.72 | 344 | 57 | 6.0 | 84 |
| **rows 500** | 22156 | 8638 | **2.56** | 2601 | 486 | **5.35** | 513 |
| rows 5000 | 203832 | 80044 | 2.55 | 26526 | 5262 | 5.0 | 5289 |
| item | 1226 | 444 | 2.76 | 102 | 14 | 7.1 | 41 |
| small | 584 | 84 | 6.95 | 40 | 8 | 4.9 | 35 |

- Gate 1, the data answer at least 2x smaller in gzip on the 500-row page:
  passes, 2.56x.
- Gate 2, server CPU per navigation at least 2x lower: passes, 5.35x (5.07x
  with the frame check's estimate: the navigation of a page of the same
  layout whose region holds a heading, about 27 µs, added to the data
  request).
- Gate 3, an uncached navigation no slower: waits for a stage where views
  navigate.

The resources here cost next to nothing; a resource that does real work
lowers both ratios by that work on both sides.
