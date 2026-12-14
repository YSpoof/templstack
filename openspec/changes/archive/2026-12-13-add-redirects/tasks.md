# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the decided answers to the
questions of `design.md`.

## 1. Server: render, destination rule, protocol

- [x] 1.1 Add the shared table `browser/testdata/redirects.json` (accepted paths with query and fragment; refused `//`, backslash, control characters, space, relative forms, `javascript:`; absolute `https` and `http` for the admitted origin and for another, user information, characters outside ASCII) and the Go validator with `ui.AllowRedirect` (`ui/redirect.go`); verify with a Go unit test that reads the table and with cases for `AllowRedirect` (admitted origin, a path, a query, user information, another scheme, `TrustOrigin` not admitting)
- [x] 1.2 Add `ui.Redirect` and `ui.Moved`: record the redirect in the render context (`internal/render/context.go`) and return a sentinel error; have `servePage` check the record after the render, drop the buffer and answer by request kind (303 or 308 with `Location` and `Vary`; the navigation form 204 with `X-Templstack-Redirect`, `X-Templstack-Page` and `Vary`; the document form without the page header for other methods), with the redirect winning over the status and a refused destination giving a logged 500 (`ui/redirect.go`, `ui/render.go`); verify with `httptest` tests for a nested component, a layout, a Go page function, a swallowed error, the navigation form, `HEAD`, an error page and a layout around it, `ui.NotFound` then a redirect, a panic (500) and a refused destination
- [x] 1.3 Add `cx.Redirect` and answer a procedure call with 204, `X-Templstack-Redirect`, `no-store` and no body, the returned value ignored, the last call winning, a panic or refused destination giving 500 (`ui/cx.go`, `ui/call.go`); verify with `httptest` tests for each scenario of "Procedure redirects"
- [x] 1.4 Answer a shard render that redirected with 204, `X-Templstack-Redirect`, `no-store`, no body and no token, and a refused destination with a logged 500 (`ui/shardserve.go`); verify with `httptest` tests for each scenario of "Shard redirects" that concerns the server
- [x] 1.5 Make `ui.Go`, `ui.Replace` and `ui.Back` panic on the server with a message that names the function (`ui/redirect.go`); verify with a unit test
- [x] 1.7 Export `ui.LocalPath(to string) bool` (decided question 5), used by the redirect code for paths (`ui/redirect.go`); verify with the shared table in `ui/redirect_test.go` and a unit test
- [x] 1.6 Document the server side: `docs/server.md` (components, `cx.Redirect`, the three answers, precedence), `docs/security.md` (the destination rule, `AllowRedirect`, `LocalPath`, why a refusal is a 500, how an endpoint checks its own value, the layout-guard ordering of decided question 6), `docs/routing.md` (Go page functions run before their layout), `docs/shards.md` (a redirect in a shard) and `docs/reference.md` (the new names); verify the examples in the text compile through the docs check of `scripts/test.sh` or match `examples/hello`

## 2. Translator and generator

- [x] 2.1 Translate `ui.Go`, `ui.Replace` and `ui.Back` in handlers and `Effect` apply functions to `$.go(x,false)`, `$.go(x,true)` and `$.back()`, and reject them elsewhere with "navigating outside a handler" (`internal/transpile/nav.go`, a hook in `internal/transpile/call.go`); verify with golden output for accepted and rejected uses and a coherence test that the helper is called with the expected arguments
- [x] 2.2 Check at generation that a constant argument passes the destination rule's form and that an external URL is accepted only as a constant (in the translator, `internal/transpile/nav.go`, which the generator runs on every handler; `internal/templgen/check.go` needs no change); verify with generator tests for each scenario of "Navigation calls in handlers" (constant path, constant external URL, refused constant, dynamic value)

## 3. Browser runtime

- [x] 3.1 Add the form validator (`browser/navigatePage.js`) and read `browser/testdata/redirects.json` and `browser/testdata/protocol.json` (the headers and statuses of each request kind) in node tests; verify with `node --test` that the validator gives the table's verdict for every entry
- [x] 3.2 Add `go(dest, {replace})` and the helper calls `$.go` and `$.back` (`browser/navigatePage.js`, `browser/expr.js`, `browser/wire.js`, `browser/runtime.js`): same-origin page in place, anything else a document, absolute `http(s)` by `location.assign`, other schemes refused with one console error, chains capped at 10; verify with `node --test` cases for each scenario of "One function for every navigation", "The browser checks destinations again" and "Redirect chains are capped"
- [x] 3.3 Follow page redirect answers (`X-Templstack-Redirect` only with the build header), use the pending entry, replace the entry on a traversal, and keep a redirect answer in the prefetch cache for one use without fetching the destination (`browser/navigatePage.js`, `browser/navigateApi.js`, `browser/navigateHistory.js`); verify with `node --test` cases under both drivers for each scenario of "Redirect answers shown in place", "History of a redirect" (link, traversal) and "Prefetch keeps a redirect answer"
- [x] 3.4 Handle procedure and shard redirects: the call rejects with `redirected` (stops the handler, not reported, `Failed()` untouched), `Pending()` stays true until the destination shows, a shard redirect replaces, a refused destination logs once and ends the call (`browser/wire.js`, `browser/runtime.js`); verify with `node --test` cases using a fake `fetch` for each scenario of "Redirected calls in the browser" and the shard and procedure scenarios of "History of a redirect"
- [x] 3.5 Document the browser side in `docs/navigation.md` (redirect answers, `go`, history, chain cap, prefetch, external URLs, no-JavaScript behavior, the changed note about redirects never being followed) and `docs/shards.md`; verify the text against the specs scenario by scenario

## 4. Example and end-to-end

- [x] 4.1 Add a sign-in demo to `examples/hello`: a page that redirects when signed out, a procedure that calls `cx.Redirect`, a layout guard, and a button using `ui.Go`; verify with the example's server test (303 for a document load, 204 for the navigation form, procedure 204)
- [x] 4.2 Extend the browser test in headless Chrome, once with each driver (`examples/hello/e2eSignIn.js`, run by `TestSignInInTheBrowser` in `e2e_test.go`): sign in through the procedure (pending stays, destination shown, one history entry pushed), a layout guard reached by a link (the redirecting URL not in history, no document load), a shard redirect replacing, `ui.Go` and `ui.Back`; verify `scripts/e2e.sh` passes for both drivers

## 5. Integration

- [x] 5.1 Walk each scenario of the seven delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-redirects --strict` passes
