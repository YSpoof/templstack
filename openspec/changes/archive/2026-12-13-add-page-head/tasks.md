# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Groups 1 and 2 are independent and can be built in
parallel (group 1 owns `browser/testdata/protocol.json`; group 2 only reads
the key `headMarker` fixed in design decision 5). Group 3 needs both. Land
after `add-redirects`, which edits `ui/render.go`, `browser/navigatePage.js`
and `browser/testdata/protocol.json` too.

## 1. Server: `ui.Head`, the region and the checks

- [x] 1.1 Make the head scanner report positions: the span of every `title` and descriptive `meta` element in the head and the offset where the head ends (`</head>`, the body's start tag, or the end), without changing the digest (`ui/head.go`); verify `ui/head_test.go`, `ui/headrules_test.go` and `FuzzHeadDigest` over its seeds (`ui/headfuzz_test.go`) pass unchanged, plus new cases in `ui/head_test.go` for the spans and the end offset (implicit end, body start, document end, upper-case tags)
- [x] 1.2 Add `internal/render` support for telling whether a context is inside a shard scope (`internal/render/scope.go`); verify a case in `internal/render/scope_test.go` for a page context, a shard context and a nested shard
- [x] 1.3 Add `ui.Head()` in a new `ui/pagehead.go`: render children into a block with the render's context, nothing in place, nothing outside a page render, failures inside a shard and inside another `ui.Head`; check each block with the scanner and the digest's `counts` rule (allowed elements, dropped comments, the three error messages of design decision 2, refusal of the render's token); verify `ui/pagehead_test.go` cases for every scenario of "Page head from a component", "What page head may hold", "Refused page head content" and "Where page head is refused", and a shard request case (built in `ui/pagehead_test.go`, `TestPageHeadInShard`, with the page case, since `ui/shardrender_test.go` belongs to other work)
- [x] 1.4 Build the region in the head step: block 0 from the head's literal elements, keys and precedence of design decision 3, markers `<!--ts^ TOKEN-->` / `<!--/ts^ TOKEN-->` at the head's end, only when `ui.Scripts` or `ui.Head` ran, the two errors of decision 4; call it from `renderPage` before the digest (`ui/pagehead.go`, `ui/head.go` `finishHead`, `ui/render.go`); verify `ui/pagehead_test.go` cases for every scenario of "Precedence in the page head", "Keys in the page head", "Head region", "Page head needs a readable head" and "Page head of error pages" (through `servePage` with error pages), a test that the digest of a page with and without `ui.Head` is equal, fuzz seeds in `ui/headfuzz_test.go` for documents with `ui.Head` blocks (no panic, digest unchanged, region inside the head), and `ui/render_test.go` and `ui/scripts_test.go` updated for the moved title
- [x] 1.5 Add `"headMarker": "ts^"` to `browser/testdata/protocol.json` and check it against the Go constant in `ui/shared_test.go` (server half of "Head marker in the shared table"); verify `scripts/test.sh ./ui/...`

## 2. Browser: swap the region

- [x] 2.1 Change `swapPage` to replace the live region, markers included, with the destination's when both are well formed (one start and one end marker, direct children of `head`, each with its own page's token), else copy the title as today; pass the shown page's token and the destination's announced token from `show` (`browser/navigatePage.js`, `browser/fakeDom.mjs` if comment nodes in `head` are missing); verify `node --test` cases in `browser/navigate.head.test.mjs` (a new file; `fakeDom.mjs` needed no change) for each scenario of "Head region follows the page" and "Title copied without a region" (title and description follow, destination without description, script-added element kept, forged token, missing region on either side, two start markers, region outside `head`)
- [x] 2.2 Read `headMarker` from `browser/testdata/protocol.json` in `browser/shared.test.mjs` and compare it with the runtime's constant (browser half of "Head marker in the shared table"); verify `scripts/test.sh` node suite

## 3. Example, end to end, documents

- [x] 3.1 Move the example root layout's title into `@ui.Head()` with a default description, and set title and description from the post in `examples/hello/posts/post.templ` and the title in the posts error page (`posts/oops.templ`, which a missing post gets; the root error page keeps the layout's defaults); verify `examples/hello` server tests (`examples/hello/head_test.go`, `hello_test.go`) for the region and equal digests across posts
- [x] 3.2 Extend `browser/navigate_e2e_test.go` in headless Chrome, once with each driver: follow a link between two posts (title and description change, shown in place), back (restored), a link to a missing post (error page's title); verify `scripts/e2e.sh` passes for both drivers
- [x] 3.3 Document `ui.Head`, what it may hold, precedence, the region, refusals and the fallback (`docs/templates.md` "Title and description", in place of `docs/server.md`, which belongs to other work; `docs/routing.md` layouts and error page sections, `docs/navigation.md` "replaces the document's title and body", `docs/reference.md`); verify every example in the documents names a file or test that exists
