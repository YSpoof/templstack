# Design

## Context

`servePage` renders the whole page into a buffer before it writes anything,
so a render can still change its answer. Pages, layouts, error pages and
shards are templ components; Go page functions run before their layout
renders. Procedures and shard renders answer `POST` calls from the runtime.
In-place navigation (`add-navigation`) fetches pages with
`X-Templstack-Navigate: 1`, never follows a 3xx, and shows a page only when
`X-Templstack-Page` equals the page's own build value. Endpoints are plain
handlers and keep `http.Redirect`.

Status: approved. The project owner approved the recommended answers to the
six questions below, which are recorded as decided.

## Goals / Non-Goals

**Goals:** redirect from any server place that can render or run, and from
browser handlers; never an open redirect; the same destination rule in Go and
JavaScript; a redirected link or call ends in place when it can, in a document
load when it cannot.

**Non-Goals:** carrying state across a redirect, redirects from endpoints,
redirects with a body, a redirect that depends on the response of a third
request.

## Decisions

### 1. API in package `ui`

- `Redirect(to string) templ.Component` (303) and `Moved(to string)
  templ.Component` (308).
- `(*Cx).Redirect(to string)` in a procedure.
- `Go(to string)`, `Replace(to string)`, `Back()` for browser code.
- `AllowRedirect(origin string) error`, a sibling of `TrustOrigin`;
  `TrustOrigin` does not admit redirect destinations.
- `LocalPath(to string) bool`: whether `to` is a path the destination rule
  accepts, independent of `AllowRedirect`, for a value from the visitor
  (decided question 5). The redirect code uses it, so there is one rule.

### 2. The render stops with a sentinel error, not a panic

The component records the redirect in the render context and returns a
sentinel error; templ passes an error up through every component, so the
render stops at any depth. A Go page function returns the same component. A
panic means 500 and stays that, so redirect and crash are never confused. The
record, not the error, decides: an error that a component swallowed still
leaves the redirect recorded, and `servePage` checks the record after the
render ends. The buffer is dropped.

Alternative: a panic recovered by `servePage`. Rejected: component code that
recovers or wraps panics would hide it, and a panic is the signal for "broken".

### 3. Protocol: header, not 3xx, for fetches

| Request | Answer |
| --- | --- |
| Page, document load (GET/HEAD) | 303 or 308, `Location`, `Vary: X-Templstack-Navigate` |
| Page fetched for navigation in place (`X-Templstack-Navigate: 1`) | 204, `X-Templstack-Redirect: /dest`, `X-Templstack-Page: BUILD`, `Vary` |
| Procedure `POST /_templstack/call/NAME` | 204, `X-Templstack-Redirect`, `Cache-Control: no-store`, no body |
| Shard `POST /_templstack/shard/NAME` | 204, `X-Templstack-Redirect`, `no-store`; the content stays until the page changes |

`fetch` with `redirect: "follow"` would run the destination blindly (an
endpoint could run twice); with `"manual"` the answer is opaque, without
`Location`. A header lets the runtime check the page list and the head digest
first. `Vary: X-Templstack-Navigate` keeps a cache from serving the 204 to a
document load or the 303 to a fetch.

Trust: for a page fetch the browser follows `X-Templstack-Redirect` only
together with `X-Templstack-Page` equal to its build value, as for any page.
A procedure or shard answer is from the framework's own endpoint, reached by
a request that carries `X-Templstack-Request`; the header is trusted there
without the build header. In both cases the destination's form is checked
again.

### 4. One destination rule

Accepted: a path that starts with exactly one `/`; query and fragment are
kept. Refused: the empty text, more than 4096 bytes as written (a longer
`Location` or `X-Templstack-Redirect` is a header that browsers or proxies may
refuse, and a guard that adds the request URI as `?next=` reaches one with a
long request), `//` at the start, any backslash, control
characters, space, any character outside printable ASCII (a `Location` header
or a header read by `fetch` carries bytes, not text, so such a character is
percent-encoded by the author), and relative forms. An absolute destination,
written `http://` or `https://` in lower case followed by a host, an optional
port up to 65535 (a browser refuses a URL with a larger one, so
`ui.AllowRedirect` refuses such an origin too) and nothing or `/`, `?` or `#`
and the rest, with no user information, is accepted only when `AllowRedirect` admitted its origin. The Go validator and the
browser validator both read `browser/testdata/redirects.json`, so one table
pins them, the length limit included (`maxBytes`). The table gives the form verdict (path, absolute http(s), refused);
the allowlist is the server's: the browser never sees it, and trusts an
absolute http(s) destination in a header the server sent only because the
server already checked admission. On the server a refused destination is a
500 that is logged, with no partial page and no `Location`.

`AllowRedirect` takes an origin of the form `https://host` or `http://host`
(a port up to 65535 may be part of the host; `http` so that a development program can
admit `http://localhost:3000`) and returns an error for anything else (a
path, `/` included, a query, a fragment, user information, another scheme).
Origins compare without regard to case and as written: `https://a.example`
does not admit `https://a.example:443`. It may be called at any time; it is
safe for concurrent use.

`ui.Go` and `ui.Replace` in a handler: an external URL only as a constant
(the generator checks the constant's form when it generates, and the
translation passes a third argument `true` to `$.go` for it, the only way the
browser accepts an absolute URL from a handler); a dynamic value must be a
path, refused at run time by the browser's check with one console error. The generator cannot check admission, which is registered at run time,
and does not try: browser-originated navigation to an external URL is the
author's own code, not an open redirect of a visitor-controlled value.

### 5. Browser: one function

`go(dest, {replace})`:

- the destination's form is checked first; an absolute `http`/`https` URL uses
  `location.assign`; any other scheme is refused with one console error;
- a same-origin path that is a page of the list, with the same head digest and
  build, is shown in place;
- anything else (not a page, other head digest, build mismatch, network
  error) loads as a document.

Links, redirects and `ui.Go` all call it. A chain (a page answering with a
redirect to a page that redirects) is capped at 10 hops, after which the
document loads. A prefetch that got a redirect answer keeps it in the cache
(30 seconds, one use), and never fetches the destination itself, so a hover
costs one request and the click follows the answer.

### 6. History

A page redirect uses the one pending entry, as an HTTP redirect would, so
`/old` never appears in history. `cx.Redirect` and `ui.Go` push; a shard
redirect and `ui.Replace` replace. Scroll and focus as for any new
navigation. Back and forward fetch again, so a redirect met on a traversal
shows the destination in place and replaces that entry. Both drivers behave
the same; the Navigation API driver uses its pending navigation, the History
API driver the entry it is about to push. As built, the Navigation API driver
hands the destination to the browser before the commit with
`NavigationPrecommitController.redirect` where it has a precommit handler;
without one (Safari, and every traversal) the address shows the original URL
until the navigation finished, then `history.replaceState` gives the entry the
destination. `go` and `ui.Go` reach the driver through
`navigation.navigate(url, { info })`, which it intercepts like a link.

One difference remains, because the Navigation API cannot remove an entry it
committed: a link push whose redirect destination is refused, without a
precommit handler, has already added its entry. The driver gives that entry
the current page's address and, once the navigation is done, goes back to
the entry the visitor was on, as the History driver never left it. The
current entry, the page and the address then match the History driver; the
refused entry stays as the one forward entry (it replaced the forward
history, as any push does), and going forward to it shows the same page.
With a precommit handler the push is cancelled and nothing differs.

### 7. Procedure redirect in the browser

The call rejects with a `redirected` error that stops the handler (so
statements after `Call` do not run) and is never reported to the console or
to `Failed()`. `Pending()` stays true until the destination is shown or the
document load starts, so a button stays disabled during the hop. A refused
destination ends the call without navigation: one console error, `Pending()`
false.

### 8. Precedence

A redirect wins over the page's status: `ui.NotFound` earlier in the render
and then `ui.Redirect` gives the redirect. A redirect inside an error page, or
inside a layout wrapped around one, is honoured as for any page.

### 9. Translation

`ui.Go(x)`, `ui.Replace(x)` and `ui.Back()` translate to `$.go(x,false)`,
`$.go(x,true)` and `$.back()`; a constant absolute URL adds a third argument
`true` (`$.go("https://pay.example/",false,true)`). They are not reactive reads; a reactive
expression that holds one is rejected with "navigating outside a handler".
On the server they panic with a message naming the function.

### 10. Tests

Go unit tests (a nested component, a layout and a Go page function each give
303 or 308; a swallowed error still redirects; the navigation form gives 204
with its headers; error-page redirect; refused destination; procedure and
shard 204; `AllowRedirect`; `ui.Go` panics on the server); translator golden
output for accepted and rejected uses; the shared table read by Go and node
tests; node tests for both drivers (procedure redirect keeps pending, stops
the handler and pushes; shard redirect replaces; cached prefetch redirect;
chain cap; external URL; refused `javascript:`); end-to-end in headless Chrome
for both drivers (a sign-in flow and a layout guard reached by a link).

### 11. Pieces that later changes reuse

- The outcome record: `render.Context.Outcome` (`render.Outcome`, with
  `Ended`) and the sentinel `render.ErrEnded` that stops the render
  (`add-status-flow` adds a status outcome).
- The 204 answer: `writeRedirectAnswer` in `ui/redirect.go`, the one
  function that writes it for pages, procedures and shards (`add-middleware`
  turns a middleware's 3xx into it, `add-forms` answers an enhanced form post
  with it).
- The browser's navigation: `follow(to, { replace, external })` in
  `browser/expr.js`, which calls the driver's `go` (`add-forms` uses it).

## Risks / Trade-offs

- [Older runtime on an open page] A runtime of an older build treats the 204
  answers as failures. → Procedure and shard calls from that page fail until
  it reloads; page fetches fall back to a document load (not HTML).
- [Open redirect through a bad destination] A destination built from user
  input. → The rule refuses everything that is not a single-slash path or an
  admitted origin, on both sides, from one table.
- [HTTP origin admission] `AllowRedirect` admits `http://host` too, so a
  production program can admit a plain-text origin. → Accepted: admission is
  an explicit call per origin, and development needs `http://localhost`.
- [Chain through an endpoint] A page redirect to a path that is not a page
  loads as a document, so an endpoint runs once as a document. → Intended.
- [Guards in layouts] Go page functions run before their layout renders. →
  Documented (decision 6 below).

## Migration Plan

Additive. No generated route changes, so no regeneration is required.
Rollback: remove the headers' handling; pages already deployed with the new
runtime fall back to document loads.

## Decided Questions

The project owner approved the recommended answer to each of the six
questions that were open; question 5 was later decided the other way.

1. **Procedure redirect history.** Push only: `cx.Redirect` pushes. A replace
   form can be added later without breaking anything.
2. **Shard redirect.** Replace: the shard was a part of the current page, not
   a place the visitor chose to go.
3. **External destinations.** Allowlist (`AllowRedirect`), for `https` and
   `http` origins. Paths only blocks real needs (payment and identity
   providers); any URL is an open redirect.
4. **A refused destination.** 500, logged. A silent fallback hides a bug and
   sends a visitor somewhere they did not expect.
5. **Validator for endpoints.** Decided the other way after the approval, by
   the designs of forms and sessions that build on this change: exported as
   `ui.LocalPath(to string) bool`. A sign-in flow receives a `next` value from
   the visitor and must test it before `cx.Redirect(next)`, or a refused
   destination is a 500. It reports whether `to` is a path the default rule
   accepts, independent of `AllowRedirect`, and the redirect code uses it.
6. **Guards in layouts.** Documented, no generated hook: `docs/routing.md` and
   `docs/security.md` say that Go page functions run before their layout
   renders, so the check goes in the page function or the work stays lazy.

Also decided with the approval:

- The answers of the framework's own call and shard endpoints need no build
  header for their redirect to be trusted; the browser checks the
  destination's form again.
- A redirect met on back or forward replaces that entry.
