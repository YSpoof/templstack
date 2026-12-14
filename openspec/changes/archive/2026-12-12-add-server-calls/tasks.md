# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Server

- [x] 1.2 Add `ui.NewProc0`..`NewProc3` with registry, reflection-based decoding and the call endpoint with all request checks; verify with `httptest` tests for every scenario of the `procedures` spec that concerns the server
- [x] 1.1 (a) Add the shard registry `ui.NewShard0`..`NewShard3` with `Component`, the checks at registration (name, duplicate, parameter types), and the endpoint `POST /_templstack/shard/NAME` with the procedures' protections, the body format and limits, and the response (content, `no-store`, `X-Templstack-Token`, status from the component ignored, 500 without detail) (`ui/shard.go`, `ui/shardserve.go`, `ui/shardserve_test.go`); verify with `httptest` tests for every scenario of "Shard registration at start-up", "Shard parameters", "Requests are checked", "Shard request body" and "Shard response"
- [x] 1.3 (b) Add scoped identities for `State` inside a shard instance, the restore of sent values with the checks of "Sent state is checked", and the shard start and end markers with the token, in `internal/render` and `rx` (`internal/render/scope_test.go`, `ui/shardrender_test.go`); verify with unit tests for page signals, shard signals, nested shards, two instances, a forged value, a changed type, an unknown in-scope entry and an entry outside the scope
- [x] 1.4 Write the procedure capture (code `p`) in payloads; verify with a unit test

- [x] 1.5 Take and return structs and slices in procedures through typed values, refusing types that cannot travel when the procedure is created; verify with `httptest` tests for a struct and a slice argument, a struct result and a forged element
- [x] 1.6 Compare `Origin` with `Host` through the standard library's cross-origin protection and add `ui.TrustOrigin`; verify with `httptest` tests for a foreign origin and a trusted one

- [x] 1.7 Fail a shard's first render when its state type or scope exceeds the request limits, naming the type and the limit; refuse a signal argument at its fourth element; answer a decoding failure during a render again with 400 and discard the output, without a panic; verify with `httptest` and unit tests for each scenario of "Shard state within the limits", "Decoding failures during a render" and "Signal argument with a fourth element"

- [x] 1.8 Recognize shard components in the generator (a component passed to `ui.NewShard0` to `ui.NewShard3` in its package): no warning for structure or plain expressions that read only the shard's signal arguments, a warning for state created inside the shard or a procedure's state, and a warning outside shards that names shards (`internal/templgen/shards.go`); verify with generator tests for each scenario of the three requirements

- [x] 1.9 Keep shard requests within the server's limits in the browser, reporting the limit and the signal once, and recognize a shard component only by a direct registration in its own package; verify with a `node --test` case with a fake `fetch` and generator tests for each scenario of "The browser stays within the server's limits" and "A shard component is known to the generator"

## 2. Translator

- [x] 2.1 Accept procedures as captures and translate `Call` in root handlers to awaited calls in an asynchronous function; reject calls elsewhere; count a procedure call as a function value call in the order rules; verify with pinned sources and rejected entries

## 3. Browser runtime

- [x] 3.1 Give bindings owners with `dispose`; verify with unit tests that disposed bindings neither run nor fire
- [x] 3.2 Add procedure captures and asynchronous handlers; verify with unit tests using a fake `fetch`: arguments encoded, result decoded, failure reported, page stays usable
- [x] 3.3 Add shard bindings; verify with unit tests using a fake `fetch`: one request per flush, latest wins, content replaced and bound, old bindings released, failure keeps content, signals inside keep values

- [x] 3.4 Refuse redirects for procedure and shard requests, abandon calls of a released page part, and let server values win in a rendered-again shard unless the browser changed them during the request; verify with `node --test` cases with a fake `fetch` for each

- [x] 3.5 Show the browser's value in a re-rendered shard's new content also through derived values without re-running outside bindings, replace a signal redeclared with another type only inside a re-rendered shard and refuse it elsewhere, compare structs and slices by value in signals, effects and derived values, skip the code after a call whose part was disposed after the answer, and bind a page once when the runtime loads twice; verify with `node --test` cases for each scenario

- [x] 3.6 Add tests for the clauses that have none: a forged slice element does not run the function, `Pending()` is false in a server render, the endpoint answers 400 for the shard limits and for the late decode failure, and the refresh pattern (a handler changes a `version` signal); verify with `httptest` and `node --test` cases for each

## 4. Example, end-to-end test, documentation

- [x] 4.1 (c) Add a search-as-you-type page with a shard (two instances of `Results` with a like counter of their own and a limit clamped on every render) to the example; extend the end-to-end test to search, to type fast, and to check that state inside a shard survives a render again (`examples/hello/search.templ`, `search_test.go`, `e2e_test.go`)
- [x] 4.3 Add a todo list to the example (procedures to add and remove, a shard for the list refreshed through a `version` signal) and extend the end-to-end test to add an item and remove it; verify `scripts/e2e.sh` passes
- [x] 4.2 Write `docs/server.md` and update `README.md`, `docs/expressions.md` and `docs/context.md` (`docs/server.md` exists, commit `ed887c7`; audited against the example and tests with `docs/expressions.md`, `README.md` and `docs/context.md`)

## 5. Integration

- [x] 5.1 Walk the spec files scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-server-calls --strict` passes (scenario walk done; the clauses without a test were added in task 3.6)
