# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Builds after `add-redirects`, `add-middleware` and
`add-forms`, which touch the same answer paths. The tasks assume the
recommended answers of `design.md`. Group 1 comes first; groups 2 to 4 can
then be built in parallel; group 5 integrates.

## 1. Request record (serial)

- [x] 1.1 Add the request record (request, cookies set, session set or ended, session read) and its installation, once per request, with a writer wrapper that writes `Set-Cookie` with the header and has `Unwrap` (`internal/render/request.go`, `ui/cookie.go`); make `*ui.Cx` implement `context.Context` (`ui/cx.go`); verify with unit tests: one record per request when entries nest, `Flush` through `http.ResponseController`, `Cx` as a context carrying the record, the panic outside a request. Built: `ui/cookie_test.go` (`TestCookieOneRecordPerRequest`, `TestCookieAnswers` "Flush", `TestCxIsAContext`, `TestCookieOutsideARequest`, `TestCookieAfterTheHeader`); the `Cx` methods are in `ui/cookie.go`, `ui/cx.go` is untouched

## 2. Cookies (`ui/cookie.go`)

- [x] 2.1 Add `ui.Cookie` and `ui.SetCookie` with the flags by mode, the `__Host-` prefix, percent-encoding, the name and size checks and the reserved name; verify with a table-driven test (`ui/cookie_test.go`) for every scenario of "Cookie flags", "Cookie names and values" and "Server code reads cookies", in both modes

## 3. Answers carry the cookies (`ui/render.go`, `ui/call.go`, `ui/shardserve.go`, `ui/formserve.go`, `internal/routes/emit.go`)

- [x] 3.1 Install the record in `ui.Page`, `ui.Assets` and the generated handler before the middleware and `RouteProtect`, regenerate the golden trees, and send or drop cookies per answer: kept with a redirect, dropped on a failed render and on a 500 of a procedure, shard or form; verify with `httptest` tests for every scenario of "Server code sets cookies" and "Cookies reach the answer", and golden output. Built: `gen.Install` as the first statement of the generated handler function; a failed `renderPage` resets the cookies; the writer drops every cookie on a 5xx answer, so `call.go` and `shardserve.go` are untouched; the form part is `add-forms`'s (`formserve.go` answers through the same writer). Tests: `ui/session_test.go` (`TestPageCookies`, `TestErrorPageCookies`, `TestCallAndShardCookies`, `TestMiddlewareRedirectKeepsCookies`), `internal/routes/handlertest` `TestMiddlewareSessions` with the golden tree `realguard`
- [x] 3.2 Answer `Cache-Control: private, no-store` for a render that read the session, unless set before (`ui/render.go`); verify with `httptest` tests for "Session-dependent pages are not stored". Built: any session function in the request, a middleware's included (`TestSessionPagesAreNotStored`)

## 4. Sessions and the browser

- [x] 4.1 Add `ui.StartSession`, `ui.Session`, `ui.EndSession` (`ui/session.go`); verify with unit tests (`ui/session_test.go`) for every scenario of "Starting a session", "Reading the session" and "Ending a session", including a malformed cookie, a fixation attempt and a shard rendered again
- [x] 4.2 Forget fetched pages when the document becomes visible again (`browser/navigatePage.js`, `browser/runtime.js`); verify with `node --test` cases for "When fetched pages are forgotten" under both drivers, with the form submission case once `add-forms` is in. Built: `createPages` (`browser/navigatePage.js`); `runtime.js` needed no change; tests in `navigate.install.test.mjs` (History) and `navigate.api.test.mjs` (Navigation API) fail without it; the form submission case goes with `add-forms` (task 5.2 there)

## 5. Example, docs, end to end

- [x] 5.1 Add sign-in, sign-out and a guarded directory to `examples/hello` as in design decision 7 (an in-memory store bounded in size); verify with the example's server test: sign-in sets the cookie and redirects, the guarded page redirects without it, sign-out deletes it, the signed-in page is `no-store`. Built with the existing procedure sign-in, before `add-forms` (whose task 6.1 makes it a form): `examples/hello/account/account.go`, `account_test.go` (`TestSignIn`, `TestSignInReplacesTheSession`, `TestStatusShardRedirectsWhenSignedOut`), `admin_test.go`, `staff_test.go`
- [x] 5.2 Write `docs/sessions.md` (cookies, flags, development mode, sessions, the store's job, fixation, expiry, sign-out everywhere, guards belong in middleware, GET and prefetch) and update `docs/server.md`, `docs/security.md`, `docs/navigation.md`, `docs/reference.md`; verify the examples compile through the docs check of `scripts/test.sh` or match `examples/hello`
- [x] 5.3 Extend the end-to-end test in headless Chrome: sign in with JavaScript on and off (on: `e2eSignIn.js`; off: built with `add-forms`, `TestSignInWithoutJavaScript` posts the sign-in form as a plain HTTP client), Back after sign-out does not show the private page, a prefetched page is fetched again after sign-in; verify `scripts/e2e.sh` passes for both drivers. Built: `prefetchedSignedOut`, `fetchedAgain`, `otherTab` (a sign-out by another tab, then `visibilitychange`), `beforeAccount` (Back after sign-out shows the sign-in page)
- [x] 5.4 Walk each scenario of the two delta specs and map it to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-sessions --strict` passes

Scenario map (5.4): Server code sets cookies → `TestPageCookies` "component", `TestCallAndShardCookies`, `TestMiddlewareSessions`; Cookie functions need a request → `TestCookieOutsideARequest`, `TestCookieAfterTheHeader`; Server code reads cookies → `TestCookieReadBackInTheRequest`, `TestCookieRead`; Cookies reach the answer → `TestPageCookies` "cookie with a redirect", `TestCallAndShardCookies` (sign-out by procedure), `TestCookieAnswers`; Failed answers carry no cookies → `TestPageCookies`, `TestErrorPageCookies`, `TestCallAndShardCookies`; Cookie flags → `TestCookieFlags`; Cookie names and values → `TestCookieAnyText`, `TestCookieRead`, `TestCookieRefused`; Starting a session → `TestStartSession`, `TestSessionDevelopmentName`; Reading the session → `TestSessionRead`, `TestCallAndShardCookies`; Ending a session → `TestEndSession`; Session-dependent pages are not stored → `TestSessionPagesAreNotStored`, `TestMiddlewareSessions`; When fetched pages are forgotten → `navigate.install.test.mjs`, `navigate.api.test.mjs`, `e2eSignIn.js`.
