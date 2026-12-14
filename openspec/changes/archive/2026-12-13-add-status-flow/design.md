# Design

## Context

`servePage` (`ui/render.go`) renders the whole page into a buffer. The status
comes from the render context: 0 (200) or 404 through `ui.NotFound(c)`, which
sets it and renders `c`. A render error or panic becomes a logged 500; the
internal marker `noPage` (`link.NoPage`, returned by generated code for a
path parameter that does not parse) becomes 404. For both, `errorPages(r,
status)` lists the error pages nearest first; generated code passes `status`
straight to `templ Oops(status int)`, so it carries any value. The first that
renders is sent with that status and the page header; when none renders, the
plain `http.Error` answer of that status, without the header. Procedures
(`ui/call.go`) answer 200 or a 500 without detail; shards
(`ui/shardserve.go`) 200 or 500 and ignore a status set inside. The runtime
already turns any non-2xx answer of a call into `Failed() == "status N"`
and a stopped handler, and shows a fetched page in place whenever it carries
the page header of its build, whatever its status.

`add-redirects`, being implemented now, adds the mechanism this change
reuses: a component records an outcome in the render context and returns a
sentinel error, so the render stops at any depth; `servePage` checks the
record, not the error, after the render; `cx.Redirect` records on the `Cx`.

Status: approved. The project owner approved the recommended answers to the
six questions below, which are recorded as decided.

## Goals / Non-Goals

**Goals:** one name for pages, layouts, shards and Go page functions, one for
procedures; the error page shows the chosen status; never a server detail in
an answer; nothing new in the browser.

**Non-Goals:** application messages that travel with a failure, response
headers from a page, statuses for endpoints, 2xx statuses.

## Decisions

### 1. API

```go
func Fail(status int) templ.Component // ends the render; error page with status
func (cx *Cx) Fail(status int)        // the call answers with status
```

`ui.Fail(http.StatusForbidden)` reads as the existing docs speak: "a page
that fails gets the nearest error page". Same verb on both sides, as
`ui.Redirect` and `cx.Redirect`. No helper per status: `net/http` already
names them.

Rejected: `ui.Error(status)` (reads as a Go `error` value), `ui.Abort`
(suggests a dropped connection), `ui.Status` (suggests setting a status and
rendering on, as `NotFound` does), helpers such as `ui.Forbidden()` (one name
per status).

### 2. Accepted statuses: 400 to 599

Any status in that range, registered or not. 1xx and 2xx are not failures, 3xx
belongs to `ui.Redirect`. A status outside the range is a programmer error:
the render fails, logged as any failed render naming the status, and the
answer is a 500 by the usual path. `ui.Fail(404)` is the same as a path that
names no page: the error page with 404. `ui.NotFound(c)` keeps its meaning
(404 with `c`'s own HTML, the render goes on).

### 3. One record, one precedence

The render context's outcome record of `add-redirects` gains a second kind,
failure with a status. Precedence: a redirect wins over a failure, a failure
over the status `ui.NotFound` set; among failures the last recorded wins, as
among `cx.Redirect` calls. `Fail` returns the same sentinel error, so a parent
that swallows it still fails the page. A panic stays a 500.

### 4. Pages: error page with the chosen status

`servePage` reads the failure from the record and takes the existing path for
404 and 500 with that status: `errorPages(r, status)` nearest first, each
inside its layouts, falling back up the tree, the plain answer of the status
when none renders. A `Fail` inside an error page, or inside a layout around
it, makes that error page fail: the next one up is tried, with the request's
status unchanged. This is what makes a guard in a layout safe: the error page
under the guarded layout fails too and the one above it renders. A chosen
failure is not logged; an error page that fails by a chosen status is not
logged either. HEAD gets the status without a body; the page header is sent
for GET and HEAD as for any rendered page.

`ui.Page` without error pages answers the plain answer of the status.

### 5. Procedures

`cx.Fail(status)` records the status on the `Cx`; the function still returns,
its value is ignored. The answer is that status, `Cache-Control: no-store`,
and the plain `http.Error` text of the status (`403 Forbidden`), never
anything the application wrote. A redirect recorded on the same `Cx` wins; a
panic is a 500. The runtime needs no change: the call rejects, the handler
stops, `Failed()` is `status 403`, and the failure is reported in the console
as any failed call.

Rejected: `cx.Fail(status, message)` with a message shown by `Failed()` (decided
question 3). A message meant for the visitor is a result: return it.

### 6. Shards

A `Fail` during a render again answers with the status, `no-store`, the plain
text, no token. The runtime keeps the content, reports once in the console as
for any failure, and with `add-pending-state` `Failed()` of the shard is
`status N`. In the page's first render a shard is part of the page, so a
`Fail` there fails the page (decision 4). `ui.NotFound` inside a shard stays
ignored.

### 7. Navigation in place: one rule

Unchanged: a fetched page carrying `X-Templstack-Page` of its build and an
equal head digest is shown in place whatever its status, address and history
as for any link; a plain answer has no page header and loads as a document.
So a link to a guarded page shows the application's 403 error page in place,
and without an error page the browser loads the plain 403.

### 8. Error pages: what changes

The parameter `status int` may hold any status from 400 to 599 that a page,
layout or Go page function chose. Signature, the generator's check, selection
and fall-back are unchanged, and so is generated code (it passes the status
through). An error page that branches on 404 and treats everything else as
"something went wrong" keeps working and shows its general branch for a chosen
status. Docs say `status` is 404, 500 or the chosen one.

### 9. Shared table

`browser/testdata/protocol.json` gains a `failures` key beside `headers` and
`attributes`: the answers of a chosen failure per request kind (page document
load, page fetched for navigation, each with and without an error page that
renders, procedure, shard), as status, content type, body (or `errorPage` for
an error page rendered with the status) and the headers each answer carries or
lacks (`BUILD` for the build, `null` for none). `add-redirects` added no rows
there. The Go test (`ui/failshared_test.go`) checks every row against the
handlers; the node tests that fake the server (`browser/runtime.fail.test.mjs`,
`browser/navigate.fail.test.mjs`) answer with the rows, and
`browser/shared.test.mjs` checks their shape.

### 10. Tests

Go unit tests: `ui.Fail` in a nested component, a layout, a Go page function,
an error page and a layout around it; swallowed error; out-of-range statuses;
precedence with `NotFound` and `Redirect`; plain answers without error pages;
HEAD; page header; no log line for a chosen status; `cx.Fail` answers, last
wins, redirect wins, panic after; shard answer and first-render failure.
Route tests in `internal/routes/handlertest` for the nearest error page with
403 and the fall-back from a guarded layout. Node tests: a 403 call sets
`Failed()` to `status 403` and stops the handler; a 403 page with the page
header is shown in place under both drivers. Headless Chrome: a guarded page
reached by a link shows the 403 error page in place.

## Risks / Trade-offs

- [401 without `WWW-Authenticate`] HTTP asks for the header with 401. → Browsers
  and applications accept it without; a middleware can add the header. Docs
  say so.
- [Error pages that assume 404 or 500] A page reads `status == 500` to decide
  the text. → Only statuses the application chose reach it; docs show a
  `switch`.
- [Guard in a layout repeated by each error page] Every error page under the
  guarded layout fails before one above renders. → Bounded by the tree's
  depth; documented.
- [Order with `add-redirects`] Both edit `render.go`, `cx.go`, `call.go`,
  `shardserve.go` and the outcome record. → This change starts after
  `add-redirects`' server group is merged.

## Migration Plan

Additive. No regeneration needed. Rollback: remove `Fail`; pages that call it
stop compiling, nothing else changes.

## Decided Questions

The project owner approved the recommended answer to each of the six
questions that were open.

1. **Name.** `Fail`, for pages and procedures alike (decision 1), not
   `Error`, `Abort` or one helper per status.
2. **Accepted statuses.** Any status from 400 to 599, registered or not; a
   fixed list would need updating and refuse rare but valid needs (451).
3. **A message with a failure.** None: `Failed()` is `status N`. Messages for
   the visitor are results; a framework channel for text next to failures
   invites server details.
4. **A status outside 400 to 599.** A logged 500, not a panic at the call: a
   panic in a component is a 500 anyway, and the log line names the status.
5. **`Fail` inside an error page.** The next error page up is tried, the
   existing fall-back for an error page that fails; it keeps layout guards
   safe.
6. **A reason value for the error page.** None, the status only: a second
   channel is new API with its own escaping and type questions, and the
   error page can read the request.
