# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the decided questions of `design.md`. Group 1 starts after the server group of
`add-redirects` is merged (it extends that change's outcome record in
`internal/render/context.go`, `ui/render.go`, `ui/cx.go`, `ui/call.go` and
`ui/shardserve.go`). After group 1, groups 2, 3 and 4 touch disjoint files
and can be built in parallel; task 3.2 also needs task 3.4 of
`add-pending-state`. Group 5 needs 1 to 4.

## 1. Server: the failure outcome and pages

- [x] 1.1 Add the failure kind to the render's outcome record and `ui.Fail(status)`, which records it and returns the sentinel error; refuse statuses outside 400 to 599 as a render error naming the status; precedence redirect over failure over `NotFound`, last failure wins (`internal/render/context.go`, new `ui/fail.go`); verify with Go unit tests for each scenario of "Failing a render with a status", "Accepted statuses" and "Precedence of outcomes"
- [x] 1.2 Have `servePage` take a recorded failure to the error pages with its status, treat a failure inside an error page or its layouts as that error page failing, log neither, and give the plain answer of the status (status text, or the number) without the page header (`ui/render.go`); verify with `httptest` tests for each scenario of "A chosen status is not logged", "Failing outside a route tree", "Status from the render" and the page-header scenarios, `HEAD` included
- [x] 1.3 Add the rows of a chosen failure per request kind (page document load, page fetched with `X-Templstack-Navigate`, procedure, shard) to `browser/testdata/protocol.json`; as a `failures` key beside `headers` and `attributes`; verify the Go test that reads the table against the handlers (`ui/failshared_test.go`) and the shape check of `browser/shared.test.mjs`

## 2. Routing

- [x] 2.1 Cover chosen statuses in the route tests: nearest error page with 403, fall-back from a guarded layout, an error page that fails with a status, no error page (`internal/routes/handlertest`, golden trees beside `golden/errorpages` and `golden/fallback`); verify each scenario of "Error page for a chosen status", "Error page", "Without an error page" and "Error pages fall back", and that the generated route code of the golden trees is unchanged. Built: the stand-ins of the golden trees know only 404 and 500, so the trees run on the real package `ui` and live in `internal/routes/handlertest/testdata` (`statuses`: nearest error page with 403 below `posts`, 410 at the root, a guarded layout around its own error page, an error page that fails with 500; `statusesplain`: no error page); `TestStatusTreesAreCurrent` keeps their `routes_templstack.go` equal to the generator's output (`UPDATE_GOLDEN=1` rewrites them) and checks that it names no `Fail`, `TestChosenStatuses` serves them; the golden trees are unchanged
- [x] 2.2 Document in `docs/routing.md` (`status` is 404, 500 or the chosen one, a `switch` example, guards in layouts and the fall-back, 401 and `WWW-Authenticate`) and `docs/reference.md`; verify the examples compile through the docs check of `scripts/test.sh` or match `examples/hello`

## 3. Procedures and shards

- [x] 3.1 Add `cx.Fail(status)` and answer a call that recorded one with the status, `no-store` and the status text, the value ignored, redirect winning, a panic giving 500, nothing logged (`ui/cx.go`, `ui/call.go`); verify with `httptest` tests for each scenario of "Procedure failures chosen by the application"
- [x] 3.2 Answer a shard render again that failed with a status with that status, `no-store`, the status text and no token (`ui/shardserve.go`); verify with `httptest` tests for each scenario of "Shard failures chosen by the application" and "Shard response", and with `node --test` cases in `browser/runtime.fail.test.mjs` (fake `fetch` answering 401 and 403 from the shared table's rows) that the content stays, the handler stops, and `Failed()` is `status N` for the shard and the procedure. Built: the server side in `ui/failcall_test.go` (`TestShardFailInAPage` and the shard cases with 401, 503, 403) and `ui/shardserve_test.go` (not found, panic); the content staying and the shard's `Failed()` as `status 401` and `status 403` in the shard case of `browser/runtime.fail.test.mjs` ("a shard answered with a chosen status keeps its content"); `Failed()` for 400, 413 and 500 in `browser/runtime.shardstate.test.mjs`
- [x] 3.3 Document `cx.Fail` and the statuses table in `docs/server.md`, shard failures in `docs/shards.md`, and why no message travels in `docs/security.md`; verify the text against the specs. Built: `docs/server.md` (which also says why no message travels), `docs/shards.md` and `docs/security.md` (section "Failing with a status")

## 4. Navigation

- [x] 4.1 Cover chosen statuses shown in place with `node --test` cases under both drivers (`browser/navigate.fail.test.mjs`, answering from the shared table's rows): a 403 HTML answer with the page header is shown in place with the link's URL and a new entry; a plain 403 loads as a document; verify each scenario of "Chosen statuses shown in place"
- [x] 4.2 Document in `docs/navigation.md` that any status of a rendered page is shown in place and a plain answer loads as a document; verify the text against the specs

## 5. Example and end-to-end

- [x] 5.1 Add to `examples/hello` a page guarded in its layout with `ui.Fail(403)`, an error page that switches on the status, and a procedure that refuses with `cx.Fail(409)` and a failure text on the page (`examples/hello/staff`: the layout of `/staff/admin` fails with 401 or 403, the error page of `staff` above it switches on the status, `staff.join` refuses a name on the team; `staff_test.go`); verify with the example's server test (403 with the error page and the page header, 409 call answer)
- [x] 5.2 Extend the headless Chrome tests, once with each driver (`browser/navigate_e2e_test.go`, `browser/navigateE2e.js`): a link to the guarded page shows the 403 error page in place, the refusing procedure shows `status 409`; verify `scripts/e2e.sh` passes for both drivers. Built in the example instead of `browser/`: `examples/hello/e2eMore.js` and `e2e_more_test.go` (`TestMoreInTheBrowser`, once with each driver), signed in as ada: the link to `/staff/admin` shows the 403 error page in place in one new entry, `join` of ada shows `status 409` (reported once in the console) and of another name `Welcome aboard.`

## 6. Integration

- [x] 6.1 Walk each scenario of the six delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-status-flow --strict` passes. Open: waits for 3.2 (`add-pending-state` has landed; 3.2 needs one node assertion).
