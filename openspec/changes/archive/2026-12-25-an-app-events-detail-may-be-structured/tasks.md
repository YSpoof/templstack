## 1. The generator and `rx`

- [x] 1.1 `DetailOf(e, fallback)` translates to `$.detailOf` with the event view, the fallback and the descriptor of its type; `Dispatch` takes one detail of any type that travels (`internal/transpile` `TestDetailSources`)
- [x] 1.2 A detail type that does not travel is refused for both, and so is more than one detail (`internal/transpile` `TestRejected`, the cases of `testdata/rejected/events.go`)
- [x] 1.3 On the server `DetailOf` returns its fallback and `Dispatch` of a struct panics (`rx` `TestDetailOfOnTheServer`, `TestDispatchOfAStructOnTheServerPanics`)
- [x] 1.4 `DetailOf` is one of the names of the dot import (`rx/exported_test.go`; `internal/templgen` `TestErrors` case `collisionnames`)

## 2. The runtime

- [x] 2.1 `DetailOf` matches exactly, else gives the fallback itself (`browser/test/detail.test.mjs`: `a detail that fits its type is the Go value`, `a detail that differs anywhere gives the fallback itself`, `an int is a safe whole number, or its decimal text`)
- [x] 2.2 A string is the text of any length; other types are read up to 65536 units of JSON; the value does not follow the script's object (`detail.test.mjs`: `DetailOf of a string is e.Detail(), of any length`, `a detail is read up to the limit of its JSON text`, `what DetailOf returns does not follow the script's object`)
- [x] 2.3 `Dispatch` sends plain data of its own, fails for an int a number cannot hold, and reads back through `DetailOf` (`detail.test.mjs`: `rx.Dispatch of a structured value sends plain data of its own`, `rx.Dispatch fails for an int a number cannot hold, and never sends it as a text`, `a dispatched struct comes back equal through DetailOf`)
- [x] 2.4 A dispatched detail is limited to 65536 bytes of UTF-8 (`detail.test.mjs`: `a dispatched detail is limited to 64 KiB of UTF-8`; `browser/test/runtime.events.test.mjs`: `rx.Dispatch with a detail over the limit fails the handler`, `rx.Dispatch measures a non-ASCII detail in UTF-8 bytes, and reports one over the limit`)
- [x] 2.5 `e.Detail()` is as before (`runtime.events.test.mjs`: `e.Detail() is a text detail, and empty for any other`)
- [x] 2.6 A stored bare number reads for a pointer to an `int` or a `float64` (`browser/test/storageState.test.mjs`: `numbers read for int (safe integers) and float64 (finite) at any depth; everything else stays strict`)

- [x] 2.7 A value without a JSON form, and the text of NaN or an infinity, give the fallback (`detail.test.mjs`: `a value without a JSON form gives the fallback, for a pointer too`, `a float64 is finite, also as a text`)
- [x] 2.8 Other shapes, a Proxy, a detail getter and a click's detail (`detail.test.mjs`: `a detail of another shape or behaviour is read as its JSON, or not at all`, `a handler sees one detail, whatever the event's getter gives next`, `a click's detail reads as an int, and as no struct`)

## 3. In a browser

- [x] 3.1 A script's object reaches a handler as a struct or as the fallback, and a dispatched struct reaches the script as a plain object (`browser/e2e` `TestStructuredDetailsInTheBrowser`)

## 4. Docs

- [x] 4.1 `docs/handlers.md` ("Details that are not texts"), `docs/scripts.md`, `docs/reference.md`, `docs/securityanswers.md`, `docs/storedstate.md` and the lists of names: no test, read against the code
