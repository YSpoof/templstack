# Tasks

Every command runs through `scripts/test.sh` (one package:
`PKGS=./ui/uitest/... scripts/test.sh`) or `scripts/capped.sh`. Builds
after `add-form-stay-flash-reset`, `add-file-uploads`, `add-tree-handler`
and `add-form-rows` are archived. Groups 1, 2 and 7 can start in parallel
(2.6 waits for 1.3); group 3 needs 1 and 2; groups 4, 5 and 6 need 3 and
run in parallel; group 8 needs 4 to 7; group 9 integrates. Shared files
have one owner: `docs/reference.md` is written in 3.6; the sections of
`docs/testing.md` from groups 4 to 6 are merged into it serially by the
main agent. Each task names the spec requirements its tests verify.

## 1. Marker parser (`internal/render/markerparse.go`, `markerparse_test.go`, `internal/render/payload.go`)

- [x] 1.1 Add `PageToken(html string) string` and `ShardStarts(html, token string) []ShardStart` (name, instance, words, payload as JSON), document order, nested instances included, markers of another token skipped; verify with a round trip over `TokenAttribute` and `ShardComments` and every row of `browser/testdata/shards.json` (`starts` parsed, `malformed` skipped)
- [x] 1.2 Add `StripFramework(html, token string) string` by design decision 6, with the attribute list read from `protocol.json` at test time and held as a table in the source; verify that it removes markers written by `Marker`, `CommentStart`, `CommentEnd`, `ShardComments` and the head marker, every `protocol.json` attribute, the runtime script and the stylesheet link, and keeps a marker of another token, an application comment and the rest byte for byte
- [x] 1.3 Add the constants of the runtime script's opening and the stylesheet link's prefix, and `render.StreamOf` beside `ProcOf`; verify with `scripts/test.sh` that the package builds. Built: `render.AssetsPath` beside them, which `ui.AssetsPath` now names, and `render.InstanceForm`, which `ui`'s instance check now names, so the parser and the server share one rule.

## 2. Server side of the helpers (`ui/testwire.go`, `ui/testread.go`, their tests, `ui/internal/link/link.go`, `ui/stream.go`, `ui/render.go`, `ui/styles.go`)

- [x] 2.1 Add the argument rule of design decision 2 as one function used by `encodeCall`, `encodeStream` and `encodeShard`; verify with a table test of every acceptance and refusal of the rule (assignable slice, `int` to `ID`, `int` to `float64` at 2^53 and beyond, whole and fractional `float64` to `int`, NaN, `Count` for `ID`, `ID` for `int`, `int` for `string`, `int32`, wrong count) and their messages
- [x] 2.2 Add `encodeCall`, `encodeStream` and `encodeShard` (paths and bodies; a signal keeps its identity; scoped signals empty); verify that every body decodes with `decodeArgs`, the stream's decoder and `decodeRequest` to the values given
- [x] 2.3 Add `formTarget(page, name)` from the code that writes a form's action, and `requestHeaders(kind)` for document load, navigation, call, shard, stream, document and in-place submission; verify that a target posts to the form (round trip through `checkForm`) and that the headers are those of "What each request carries", their names among `ui`'s constants and `protocol.json`. Built: `formTarget` also returns the form's name; the action's code moved from `rx/ref` to `render.FormAction`, which `ref.FormRef` and `formTarget` both call; `requestHeaders(kind, origin)` takes a `link.RequestKind`; the header names it sets are `ui`'s constants, `requestHeader` and `tokenHeader` new
- [x] 2.4 Add the readers (`ui/testread.go`): redirect, refresh names, emitted events, stay and keep-values, flash by cookie or header, form errors (empty map for `{"errors":{}}`, row keys), stream frames, and the cookie codec; verify each by reading what the server's writer wrote, and the cookie codec in both modes. Built: also `readToken` (a shard's token header, else the page's announcement); the cookie codec is `testCookieName`, `testCookie` and `decodeCookie`, the name rule shared with `checkCookieName` through `cookieNameProblem`
- [x] 2.5 Install all of them under `ui/internal/link` and rewrite its package doc (`link.go:1-5`) to name `ui/gen` and `ui/uitest` as its users; verify with `scripts/test.sh`. Built: also `link.FormFiles`, the file fields of a form, with the stand-in `formFiles` in `ui/testwire.go` (no form has one until `add-file-uploads`)
- [x] 2.6 Use the constants of 1.3 in `ui/render.go:256` and `ui/styles.go:83`, and install `render.StreamOf` in `ui/stream.go`; verify that the page tests of `ui` pass unchanged

## 3. Client and answer (`ui/uitest/doc.go`, `client.go`, `answer.go`, `fake_test.go`, their tests, `ui/uitest/internal/fixture`, `docs/testing.md`, `docs/reference.md`)

- [x] 3.1 Add the fixture of design decision 11 (both trees, committed generated code); verify that it builds with `PKGS=./ui/uitest/... scripts/test.sh`. Built: the second tree is `ui/uitest/internal/other` (a directory below the fixture would be a route of its tree); `fixture.App()` serves `/panic` and `/abort` as plain handlers beside `Handler()`, since a page's panic is the 500 page; an error page `Missing` for "Not found"; `add` refreshes a shard `list`, as the spec's scenario says, not `results`; the form `avatar` with a file field and a field of files; no rows `Items` yet (see 6.1)
- [x] 3.2 Add the fake `testing.TB` and the handler spy (`fake_test.go`); verify with a test that a `Fatalf` through it stops the goroutine and records the message
- [x] 3.3 Add `New`, `With`, `Get`, `Navigate`, `Do`, `Header`, `Cookie`, `SetCookie`, the jar and panic recovery (`client.go`); verify "A client is one visitor of one handler", "Failures of a helper", "Subtests", "What each request carries", "No build header", "Cookies between requests", "Loading pages" and "Any other request", in both modes, with a `__Host-` session set, sent and deleted. Built: "Another tree" also checks that the other tree's own handler serves its procedure
- [x] 3.4 Add `Answer`, `Clean`, `Redirect`, `Value`, `Refreshes`, `Emitted` (`answer.go`); verify "Answers", "Clean bodies", "Reading a result" (with `Call` stubbed through `Do`) and the `Emitted` scenario on a hand-made answer
- [x] 3.5 Verify "Fake time" for the client: a test inside `synctest.Test` gets pages and sets cookies through a client
- [x] 3.6 Write `docs/testing.md` (setup, clean bodies, cookies and a second visitor, subtests, headers, what each request carries, `Do` and `X-Templstack-Page`, the two known gaps, what is promised and what is not) and the section "Test helpers" of `docs/reference.md` with a row per name of design decision 1; verify that every snippet is the body of an `Example` function in `ui/uitest/example_test.go`, which runs. Built: the snippets are whole `Test` functions of `ui/uitest/example_test.go`, since an `Example` has no `t`; `TestDocsSnippets` fails when a snippet of the guide is not one of them. The guide's sections of groups 4 to 6 are written in the same file. A test of the exported names (`ui/uitest/exported_test.go`) pins the surface of decision 1

## 4. Calls and streams (`ui/uitest/call.go`, `call_test.go`)

- [x] 4.1 Add `Call`; verify "Calling a procedure", "Arguments are checked as a call site checks them" (with the spy: no request on a refusal), "What a call asks of the page" and "Reading a result" against the fixture
- [x] 4.2 Add `Stream` and `Frames`; verify "Streams" and "Fake time" (the ten-second stream inside `synctest.Test`)
- [x] 4.3 Write the procedures and streams section of `docs/testing.md` (the argument rule; ending a stream); verify as in 3.6

## 5. Shards (`ui/uitest/shard.go`, `shard_test.go`)

- [x] 5.1 Add `Answer.Shard`, `Placement` and `Refresh`; verify "Finding a shard on a page" and "Rendering a shard again" against the fixture, the own-state divergence included
- [x] 5.2 Write the shards section of `docs/testing.md` (scoped signals sent empty); verify as in 3.6

## 6. Submissions (`ui/uitest/submit.go`, `submit_test.go`)

- [x] 6.1 Add `Submit`, `InPlace`, `File`, `FileType`, `FormErrors`, `Stayed` and `Flash`; verify "Submitting a form", "Files", "Answers to a submission" and "Flash of an answer" against the fixture, and round trips of the sent bodies through `render.DecodeForm` and `render.DecodeMultipart`. Built: "Files" against the fixture's form `avatar`, and round trips through `render.DecodeForm` and `render.DecodeMultipart`; a form's file fields come from its registered field table (`formFiles` in `ui/testwire.go`, through `render.FileFields`). "Rows" and "Row error" (built with add-form-rows): `TestSubmitRows` against the fixture's form `order` (`fixture.Order`, rows `Items` placed on `/signup`), in place and without JavaScript.
- [x] 6.2 Write the forms section of `docs/testing.md` (with and without JavaScript, rows, files, the stay, the flash); verify as in 3.6

## 7. Rewrite check (`internal/testcompare`)

- [x] 7.1 Add the `go/ast` tool of design decision 10: per test function, the literals used in comparisons and case tables, and the test and subtest names of `go test -v`, compared between a commit and the working tree; verify with its own tests on two small fixture files (a kept assertion passes, a changed literal and a lost subtest fail). Built: a record per test function and per function that takes a `*testing.T` or `testing.TB`; it counts the literals of `==`/`!=` operands, of check calls (`Contains`, `HasPrefix`, `DeepEqual`, ...) and of every composite literal in the body, the calls of `Error*`, `Fatal*`, `Skip*` (an added skip named) and `t.Run`, and the literal subtest names; with `-run-before` and `-run-after` it compares the names two `go test -v` outputs ran. What it cannot see is in `internal/testcompare/doc.go`. Run as `scripts/capped.sh go run ./internal/testcompare -base REV DIR...`; each addition is tested on a before-and-after pair of its own

## 8. Examples (one commit; batches own their directories)

Each batch rewrites the example tests of its directories on `uitest`: same
assertions and wanted values, private helpers and the marker regular
expression gone, redirects fetched where the old client followed them.
Each is verified with `PKGS=./examples/<dir>/... scripts/test.sh` for each
directory.

- [x] 8.1 Pages: attributes, components, counter, daisyui, devsignals, events, expressions, fields, getforms, handleroptions, layouts, leaveguard, links, lists, marks, ownworker, pagehead, params, prefetch, refs, routing, serviceworker, snapshots, styles, toggles, triggers, urlstate, windowevents Built: also `fieldcomponent` and `runtimeevents`, added since the plan; in two batches.
- [x] 8.2 Navigation and rules: endpoints, keepnav, navigation, redirects, rules, singlepage, statuses Built: also `leave` and `listeners`.
- [x] 8.3 Procedures, streams and sessions: appevents, cookies, effects, errorhook, middleware, procedures, procpolicy, sessions, streams Built: also `money`.
- [x] 8.4 Shards and forms: csp, deferred, forms, keep, morph, optimistic, refresh, shardoptions, shards, shardstate, transitions Built: also `uploads`; `examples/formrows` was written on `uitest` by `add-form-rows`.
- [x] 8.5 Run `internal/testcompare` between the commit before the rewrite and the rewritten tree; verify it reports no difference, or only differences each explained in the commit message, and commit the 55 files alone Built: 61 files, not 55. `testcompare` reports only removed private helpers, status checks moved from a helper into the test, transport-error checks gone with the real server, and wire literals read as typed values; each is explained in the commit messages. An independent review then compared old and new files side by side and found 19 assertions that had become weaker (checks moved from the raw body to `Clean()`, a stray `Location`, an empty refresh header, the flash cookie of a document submission, host-with-port matching in `listeners`); commit `30b555ea` restores them.

## 9. Integration

- [x] 9.1 Check that no example test outside end-to-end files holds `_templstack/` or `data-ts-[` except in `Do` requests, and that no source file passes 800 lines; verify with `grep` and `wc -l` Built: 33 example test files still hold `_templstack/` or `data-ts-` strings outside `Do` requests, on purpose: they assert the framework's own markup or URLs (markers, kept attributes, `pages.js`, the runtime script) on `Answer.Body`, which the rewrite rule keeps on the wire. No source file passes 800 lines (`examples/daisyui/styles/daisyui.mjs`, 1169 lines, is the vendored plugin).
- [x] 9.2 Run the whole suite; verify `scripts/test.sh` and `scripts/e2e.sh` pass Built: `scripts/test.sh` and `scripts/e2e.sh` pass on the tree that holds the package, the rewrite and `add-form-rows` (1360 node tests, 64 packages end to end).
