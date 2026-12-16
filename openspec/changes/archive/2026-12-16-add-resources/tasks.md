# Tasks

## 1. Resources: declared, called inline, served

- [x] 1.1 Tests first (`ui/resource_test.go`, `ui/resourceinline_test.go`, `ui/resourceserve_test.go`): declaration panics, memo, middleware placement, page and shard statuses, read-only on both paths, the request a resource sees, endpoint statuses, limits, items, redirect, `recoverPanic` with `stopRender`
- [x] 1.2 `ui/resource.go`, `ui/resourceinline.go`, `ui/resourceserve.go`, `checkPlacementOf`, `writeRecord`, `stoppable`, routing; tests pass

## 2. A page carries the results its browser reads

- [x] 2.1 Tests first (`internal/render/resourceresult_test.go`, `ui/resourceembed_test.go`): consumer rule, member `r`, discarded fallback, shard answer digest, escaping, embedded equals the endpoint
- [x] 2.2 `internal/render/resourceresult.go`, payload entry, table member `r`, table reader; tests pass

## 3. Templates read resources reactively

- [x] 3.1 Translator tests first (`internal/transpile/resource_test.go`, testdata `api/resources.go`, `rejected/resources.go`): capture code and descriptor `q`, `Get` reactive and in handlers, nested literal rejected, `Refresh`, `Pending`/`Failed`, `ctx` and `Consumed(ctx)` dropped, constructor rejected, order and `PreventDefault` after a read
- [x] 3.2 `internal/transpile/resource.go`, `call.go`, `types.go`, `proc.go`, `expr.go`, `order.go`, `prevent.go`; tests pass
- [x] 3.4 Generator goldens first (`testdata/golden/resources`): component-argument and derived-in-handler warnings, reactive markers and blocks capture the resource, consumer reads beside static ones; the `ResourceRead` record is left for the navigation stage
- [x] 3.5 `internal/templgen` `isState`, `Consumed(ctx)` rewrite, warnings; goldens pass; `rx/ref` checks a `q` capture
- [x] 3.3 Coherence: Go key (`render.EncodeArgs`) equals the browser key for every argument shape

## 4. The browser caches, batches and waits for resources

- [x] 4.1 Node tests first (`resource.test.mjs`, `resource.refresh.test.mjs`, `reactive.notyet.test.mjs`)
- [x] 4.2 `browser/resource.js`, `notYet`, `observed`, table member `r` (parseTable accepts it, `signaltable.json` case), capture `q`, `dropUnobserved`; tests pass
- [x] 4.4 Audit fixes: refreshed sets left unshown are dropped, shard fills older than a refresh skipped, a guard keeps its value while waiting, handler and ui.After stops warn and ask, fetch waits for a refreshed set, Effect brake and start value, 256 unshown sets per name, superseded redirects ignored, a throwing request fails its sets
- [x] 4.3 Block silence: `browser/block.js` lets a NotYet pass silently, and a marker value in a block that waits is read again tracked (`resource.block.test.mjs`)

## 5. Procedures and forms refresh resources

- [x] 5.1 Server: `Refreshable`, `cx.Refresh(resource)`, `X-Templstack-Resources` on procedure and form stay answers; Go tests
- [x] 5.2 Browser: the names of `X-Templstack-Resources` (`refreshNames(response, resourceHeader)`), refresh after a call or stay, `dropUnobserved` when sent; Node tests

## 6. Tests read resources

- [x] 6.1 `uitest.Client.Resource`, `uitest.Embedded`, `Answer.Refreshes` of a resource, link encoders and readers; tests pass

## 7. Example and docs

- [x] 7.1 `examples/resources` with Chrome tests (no request at first load, debounce, pages, refresh, retry)
- [x] 7.2 `docs/resources.md` and pointers; the hot files edited

## 8. A mutation's answer carries the resources it refreshes

- [x] 8.1 Decided: not built. Riders of resources would take far more than 150 lines beside the shard riders; a resource `cx.Refresh` names is asked for after the answer, one request per name
