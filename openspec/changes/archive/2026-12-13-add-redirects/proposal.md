# Proposal

## Why

An application cannot send a visitor somewhere else. Sign-in flows, guards on
a layout, a page that moved and a handler that finishes a task all need it,
and today only an endpoint can (`http.Redirect`). A page cannot stop its
render and redirect, a procedure cannot send the visitor away after it
saved, and browser code has no way to go to another page. The in-place
navigation of `add-navigation` also never follows a redirect, so every
redirected link costs a document load.

## What Changes

- Server code redirects from a page, a layout, an error page, a shard or a Go
  page function with `ui.Redirect(to)` (303) or `ui.Moved(to)` (308): a
  component that records the redirect in the render context and stops the
  render at any depth. The whole page is buffered, so nothing was sent; the
  buffer is dropped. A procedure redirects with `cx.Redirect(to)`.
- Browser code navigates with `ui.Go(to)`, `ui.Replace(to)` and `ui.Back()`,
  written inside event handlers and `Effect` apply functions and translated
  to calls of the runtime. They panic on the server and are refused in
  reactive expressions.
- Protocol: a document load gets a real 303 or 308 with `Location`. A page
  fetched for navigation in place, a procedure call and a shard render get a
  204 with the header `X-Templstack-Redirect`, because `fetch` would either
  follow a 3xx blindly (an endpoint could run twice) or give an opaque answer
  without `Location`.
- The runtime has one function, `go(dest, {replace})`, used by links,
  redirects and `ui.Go`: a page of the application is shown in place, anything
  else loads as a document. Redirect chains are capped at 10. A prefetch keeps
  a redirect answer and never fetches the destination.
- One destination rule on both sides, pinned by the shared table
  `browser/testdata/redirects.json`: a path starting with exactly one `/`, or an
  absolute `https` or `http` URL whose origin `ui.AllowRedirect` admitted. Everything
  else is refused, so a redirect cannot be turned into an open redirect.
- Endpoints (`//templstack:handler`) keep using `http.Redirect`.
- Without JavaScript page redirects are plain HTTP and work.

`ui.LocalPath(to)` tells code whether a value from the visitor is a path the
rule accepts, before it redirects to it.

Not in this change: redirects from endpoints, flash messages or state carried across a redirect,
redirects with a body, streaming responses.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: `ui.Redirect` and `ui.Moved`, the answers for each kind
  of request, precedence over the status, the destination rule,
  `ui.AllowRedirect`, `ui.LocalPath`.
- `procedures`: `cx.Redirect`, the 204 answer, and what the browser does
  with it.
- `shards`: a redirect during a render again.
- `client-navigation`: following redirect answers in place, `go`, history,
  chain cap, prefetch, destination check in the browser.
- `reactive-expressions`: `ui.Go`, `ui.Replace` and `ui.Back` in handlers and
  effect functions.
- `expression-translation`: how those calls are translated.
- `browser-runtime`: the framework's 204 redirect answer is not an HTTP
  redirect of a server request.

## Impact

- Code: `ui` (new `redirect.go`; `render.go`, `cx.go`, `call.go`,
  `shardserve.go`), `internal/render/context.go`, `internal/transpile` (new
  `nav.go`, a hook in `call.go`), `internal/templgen/check.go`, `browser`
  (`expr.js`, `wire.js`, `runtime.js`, `navigatePage.js`, `navigateApi.js`,
  `navigateHistory.js`, `navigate.js`), the shared tables
  `browser/testdata/redirects.json` and `browser/testdata/protocol.json`, and
  a sign-in demo in `examples/hello`.
- Docs: `docs/navigation.md`, `server.md`, `shards.md`, `security.md`,
  `reference.md`, `routing.md`.
- Compatibility: nothing existing changes meaning and generated routes are
  unchanged. A page that is open when a redeploy brings redirects runs a
  runtime of the older build, which treats the 204 answers as failures; the
  build value already makes a page of the newer build load as a document, so
  the exposure is limited to procedure and shard calls from an open old page.
