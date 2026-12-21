# How often a middleware runs

For someone who has read `docs/middleware.md`. A middleware runs once each
time a request passes a chain it is in, and one HTTP request may pass several
chains: this page counts the runs of a root middleware per kind of request,
makes a side effect run once with `ui.OncePerRequest`, and says which requests
reach a root middleware and how to tell the runtime's page requests apart.


A middleware runs once each time a request passes a chain it is in, and one
HTTP request may pass several chains: its own (the page's, the endpoint's,
the procedure's), then, for a page data request, a view navigation or a
mutation whose answer carries resources, one more for each resource it
reads, behind that resource's own chain. Each read is answered as the
resource's endpoint would answer it (`docs/resources.md`): its chain runs
against the request the endpoint would get, built from the request as it
arrived, so a data path never gives a visitor more than the endpoint does. A
root middleware is in every chain, so it runs:

| Request | Runs of a root middleware |
| --- | --- |
| A page's GET or HEAD, the reads of its render included | 1 |
| A resource endpoint's request, any number of reads | 1 |
| A page data request, a view navigation | 1 for the page, + 1 per resource read |
| A procedure call whose answer carries resources | 1 for the procedure, + 1 per resource |
| A form submission in place whose answer carries resources | 1 for the page, + 1 per resource |
| A live connection | 1 per live shard, live resource and server event it lists, none of its own; an update of its names likewise |

"Per resource" counts resources, not reads or directories: two reads of one
resource are one run, two resources of one directory are two. Every run gets
the request as it arrived, its cookies (`r.Cookie`) unchanged; a resource's
run gets `POST /_templstack/resource/NAME`, the endpoint's request. The runs
of one HTTP request share its record: a cookie an earlier run set with
`ui.SetCookie` is what `ui.Cookie` reads in a later one, and a session it
started is what `ui.Session` gives. A live connection is one HTTP request
too: every check runs before its answer's header, which carries the cookies
of every run, a refusing run's included, with the `Set-Cookie` lines the
runs add to their writers, the last line of each cookie (its name, path and
domain), before the record's own, so a name set both ways ends with
`ui.SetCookie`'s value; a run that panics or answers 5xx sends none but
those of `ui.OncePerRequest`, as an endpoint's 5xx answer does; an item
listed later comes in an update of the connection's names, an HTTP request of its own whose answer carries its
runs' cookies; when they start or end a session, that answer is a 409 and
the page connects again. Nothing a run puts in the request's context reaches
another run.

Header lines a resource's run adds to its writer go out with the page's
answer (a page data request, a view navigation), each repeated line once; a
riding resource's run writes nowhere, but its `ui.SetCookie` goes out with
the mutation's answer.

So a middleware with a side effect does it once per run: a token refresh at
an identity provider, a rate counter, an audit log line. Make it idempotent
per request with `ui.OncePerRequest(ctx, key, fn)`: the first call for `key`
in the HTTP request calls `fn` and keeps its result; every later call, in
any run of any chain of that request, returns it without calling `fn`.
Without it, a refresh runs again with the same expired cookie, a provider
that revokes a used refresh token fails it, and the failed run's clearing of
the cookies goes out with the page: a navigation signs the visitor out.

```go
type identityKey struct{}

//templstack:middleware
func Identity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := ui.OncePerRequest(r.Context(), identityKey{}, func() *auth.User {
			user, fresh, err := auth.Verify(r.Context(), ui.Cookie(r.Context(), "access"), ui.Cookie(r.Context(), "refresh"))
			if err != nil { // the provider refused the refresh: signed out
				ui.SetCookie(r.Context(), "access", "", -1)
				ui.SetCookie(r.Context(), "refresh", "", -1)
				return nil
			}
			if fresh != nil { // refreshed: the new tokens go out once
				ui.SetCookie(r.Context(), "access", fresh.Access, fresh.AccessLife)
				ui.SetCookie(r.Context(), "refresh", fresh.Refresh, fresh.RefreshLife)
			}
			return user
		})
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), user)))
	})
}
```

The key is a value of an unexported type, as a context key is; `fn` sets
cookies with `ui.SetCookie`, which every run's answer carries, not with
header lines of one run's writer. The cookies `fn` sets belong to the kept
value: a run that fails after it (a live connection's check that panics or
answers 5xx) drops its own cookies but not those, and an answer of 500 or
above (a page render that fails, a procedure that panics) still carries
them, since no later run sets them again. A cookie set outside `fn` is
dropped from a failed answer as before. Calls for one key wait for
each other, also from goroutines of one request; a call `fn` makes for its
own key, directly or through another key's `fn`, panics instead of waiting
for itself. Keep only what every run would compute
alike from the request as it arrived, the middleware's own result: a value
a run derived from the page's URL kept this way reaches the resources, which
must answer as their endpoints do. A refresh at a live connection's checks
goes out with the connection's answer, as on every other path.

Which requests reach a root middleware at all: every same-origin request,
any method, at every address of the tree (a page, an endpoint, a path that
names no page), and every `GET`, `HEAD` or `OPTIONS` from anywhere; a
cross-site request with another method reaches none, but at an endpoint
that admits it: an `open` one, or a protected one for a trusted origin
(`docs/securityanswers.md`, What stays yours). Two rules follow:

- A middleware with a side effect (refreshing tokens, rotating a session,
  writing an audit line) must itself be safe for any request that reaches
  it. A cross-site `POST` never does, but a cross-site `GET` of any
  address and a same-origin `PUT` to a page do, so do not spend a token for
  a request you will refuse.
- A middleware that adds a header to "everything that is not X" also adds it
  where you did not think of: a `Clear-Site-Data` for "not a data request,
  not a navigation" lands on the 405 of a `PUT` to a page, which runs the
  page's chain. Decide by what the request is (`r.Method`,
  `ui.IsNavigation(r)`, `ui.IsDataRequest(r)`), never by what it is not.

A value a middleware updates for the later runs of the request (a counter,
the latest of a rotating token) is kept as a pointer to a small struct:
every run gets the same pointer and changes what it points to. The runs of
one request are sequential today, each chain after the one before; guard the
struct with a `sync.Mutex` all the same if a run may outlive its chain (a
chain behind `http.TimeoutHandler`, whose handler keeps running past its
deadline).

```go
type rateKey struct{}

type rate struct {
	mu    sync.Mutex
	reads int
}

counter := ui.OncePerRequest(r.Context(), rateKey{}, func() *rate { return &rate{} })
counter.mu.Lock()
counter.reads++
counter.mu.Unlock()
```

A middleware that changes the visitor for the rest of a page's request
(it rotates a session's tokens and hands the new viewer on in the context)
does not reach the reads of a view navigation: each runs behind its
resource's chain, with the request as it arrived. Such a middleware calls
`ui.AnswerWithPage(r.Context())` in the page's chain before `next`: the
view navigation is answered with the whole page, as its GET navigation
(`docs/pageviews.md`), whose render reads with the context the page's chain
handed on. It costs one server render instead of the data answer, and does
nothing on any other request, nor from a resource's chain, which runs after
the page's. `ui.IsDataRequest(r)` and `ui.IsViewNavigation(r)` tell those
POSTs to a page's URL from a form submission; decide by them, never by
`r.Method` alone.

`ui.IsNavigation(r)` tells the runtime's navigation in place that the server
answers with the page: the `GET` (or `HEAD`, a prefetch too) with
`X-Templstack-Navigate: 1`. It stands for a document load, so a middleware
that treats a document load in a way a page on screen must not see (it answers
`Clear-Site-Data`, which would end the page the runtime keeps) asks it to tell
the two apart. The four predicates give each of the runtime's page requests
its own answer:

| Request | `IsDataRequest` | `IsViewNavigation` | `IsNavigation` | `IsPrefetch` |
| --- | --- | --- | --- | --- |
| document load (`GET`) | false | false | false | false |
| navigation in place (`GET`, `X-Templstack-Navigate: 1`) | false | false | true | false |
| page fetched ahead (that `GET` with `X-Templstack-Prefetch: 1`) | false | false | true | true |
| `X-Templstack-Prefetch: 1` alone (`GET`, no navigate header) | false | false | false | true |
| browser's own prefetch of a link (`GET`, `Sec-Purpose: prefetch`) | false | false | false | true |
| page data request (`POST`, `X-Templstack-Data: 1`) | true | false | false | false |
| view navigation (that `POST` with `X-Templstack-Navigate` and `X-Templstack-Frame`) | true | true | false | false |
| view navigation fetched ahead (that `POST` with `X-Templstack-Prefetch: 1`) | true | true | false | true |
| a read of a data request fetched ahead, in its resource's chain | false | false | false | true |
| any other `POST` with `X-Templstack-Prefetch: 1` | false | false | false | false |

Every navigation in place is `ui.IsNavigation(r) || ui.IsViewNavigation(r)`.
`ui.IsPrefetch(r)` is true for a request sent ahead of a navigation: the
runtime's request fetched on press, hover, focus, touch or in view, the
request its click would send (a page's `GET`, a navigation too, or, for a
page the browser renders, the view navigation's data request), and the
browser's own prefetch or prerender of a link. It reads
`X-Templstack-Prefetch: 1` with or without `X-Templstack-Navigate`: the
runtime sends both, and a test that sends the prefetch header alone reads
true too; on a `POST` only for a page data request, and in the chain of each
resource it reads, so a resource's middleware skips what the page's skips
(`TestIsPrefetchInResourceChain`). The answer to a runtime prefetch is shown as the page when the
visitor navigates, without a second request, so what a middleware skips for a
prefetch does not run at the navigation either, for the data request as for
the `GET`: a `GET` that changes state is
wrong (`docs/navigation.md`); `ui.IsPrefetch` leaves out a counter or an
analytics mark that the navigation should not double (`TestIsPrefetch`).
`ui.IsNavigation` reads the method and a header alone, so it answers the same
in a page's chain and in a wrapper around `Handler()`; any client sends the
header: it tells what the runtime asks for, never who sent it, and decides no
access (`TestIsDataRequestAndViewNavigation`).

In a wrapper around a tree's `Handler()`, which does not know the route yet,
`ui.IsDataRequest(r)` depends on the process-wide navigation setting: true
for a `POST` with `X-Templstack-Data: 1` only while `ui.ServerNavigation(false)`
is set. A test binary that does not apply the application's settings sees
another answer than production: apply the same settings in the test, or have
such a wrapper compare the header itself
(`r.Method == http.MethodPost && r.Header.Get("X-Templstack-Data") == "1"`).
`ui.IsPrefetch(r)` follows it there: for the runtime's `GET` prefetch it is
true, for a page data request fetched ahead only while
`ui.ServerNavigation(false)` is set, so the data request of an `ssr=false`
page under the default counts as no prefetch in such a wrapper; ask in the
tree's middleware instead (`TestIsPrefetchAroundHandler`). It is not widened
on purpose: outside the tree a `POST` with those headers may be a form
submission of a tree that ignores them, and a wrapper that skips work for a
prefetch would skip it for a request that changes state, which a `GET` never
is.

A prefetch declined with `204` while a flash waits (`docs/sessions.md`,
"Flash messages") is declined by the page's handler, after the page's chain:
that chain ran, and what it set (a session's renewed cookie, any
`ui.SetCookie`) goes out with the `204`. A middleware that must not do it for
a prefetch asks `ui.IsPrefetch`.
`ui.IsViewNavigation(r)` and `ui.ErrorPage(w, r, status)` need a request the
tree is serving: for a request built by hand outside a route tree,
`ui.IsViewNavigation` is false and `ui.ErrorPage` answers the plain status,
the same bytes as where no page is read. The error page itself is seen only
through a served request: test such middleware through the tree, with
`ui/uitest` (`docs/testingguards.md`).
