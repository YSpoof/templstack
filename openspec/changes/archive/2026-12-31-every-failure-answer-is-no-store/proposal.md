# Change: Every failure answer is no-store

## Why

A failure answer kept the `Cache-Control` a chain set. A chain that lets
shared caches keep a page would then have them keep its failures too: an error
page, or a refusal made for one visitor, served to every other visitor, with
the cookie beside it when the request set one.

## What Changes

- Every answer with a status from 400 to 599 that the framework writes is
  `Cache-Control: no-store` and carries no CDN cache field, whatever a
  middleware or a handler around the framework's set.
- Error pages, `ui.NotFound`'s page and the 422 page are no longer
  `private, no-cache`; a failure after a session read or with a flash is
  `no-store`, not `private, no-store`.
- A route handler's and a listed endpoint's 405 is `no-store` whatever the
  chain set.
- The 412 and 416 of a file (a runtime module, a `ui.Files` file, the service
  worker) are `no-store` without CDN fields; a 200, 206 and 304 keep theirs.
- A success, a redirect, a 304 and a middleware's own refusal keep what was
  set. A failure a middleware writes in place of the framework's is `no-store`
  too.
- Limits: a wrapper outside the handler that replaces a failure sets its own
  cache headers; `ServeMux`'s bare 400 for `*` keeps what was set.

## Impact

- Specs: `routing` (one requirement added, five changed); `flash-messages`
  (two changed); `sessions`, `procedures`, `guarded-code`,
  `client-navigation`, `page-rendering` (one changed each).
- Code: `ui/fail.go`, `ui/cookie.go`, `ui/render.go`, `ui/route.go`,
  `ui/formserve.go`, `ui/encoding.go`, and every place of `ui` that writes a
  failure.
- An application loses the caching of a not-found page or an error page
  through a chain's header. To cache one, answer it from a handler of its own.
