# Proposal

## Why

One branch was built without a change of its own. A flash is kept in a cookie
that the next render reads and the answer deletes. When the runtime fetched a
page it could not show in place (a page marked `csr=false`, or one whose head
digest differs from the page on screen), the server's render consumed the flash
and deleted its cookie, then the runtime discarded that answer and loaded the
address as a document, which showed no flash: a sign-out that redirects to a
`csr=false` login page lost its "Signed out." message.

## What Changes

- `flash-messages` ADDED "A flash survives a navigation shown as a document": a
  navigation request, a view navigation included, names the head on screen in
  `X-Templstack-Head`; a page that rendered with 200, without a redirect, whose
  head digest differs (a `csr=false` page has none), is answered `204 No
  Content` with the build and `Cache-Control: no-store`, no body, none of the
  render's cookies and the flash cookie not deleted; every other outcome
  (an error page, `ui.Fail`, `ui.NotFound`, a redirect, no header) is answered
  as before, so a page a guard hides and a path naming no page answer alike; a
  prefetch is never answered so.
- `sessions` ADDED "A page answered as a document load sets no cookie of its
  render": the short answer drops the render's cookies, a started session
  included; those of a middleware before the page and of `ui.OncePerRequest`
  stay.
- `client-navigation` ADDED "A navigation names the head on screen" and "The
  server's short answer loads the address as a document": a 204 with this
  build and no redirect, to a request that is no prefetch, loads the address as
  a document under both drivers; a redirect's destination that loads as a
  document is loaded, not the address that redirected.
- `page-views` ADDED "A view navigation names the head on screen": the data
  request and its prefetch send the header; a prefetch given the short answer
  is dropped.
- `page-modes` MODIFIED "A csr=false page is rendered on the server alone": a
  navigation naming the head on screen is answered with the short answer.

## Impact

`ui/render.go` (`answerPage`, `otherHead`, `answerDocument`, `savedRecord`),
`ui/head.go`, `ui/flash.go` (`keepFlash`), `browser/navigateFetch.js`
(`navigateHeaders`), `browser/navigateView.js`, `docs/sessions.md`,
`docs/navigation.md`, `docs/redirects.md`, `docs/pageviews.md`,
`docs/reference.md` (the `X-Templstack-Head` row). Specification only: no code
is changed here.
