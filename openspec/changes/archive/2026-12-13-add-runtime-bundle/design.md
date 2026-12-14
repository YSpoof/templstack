# Design

## Decisions taken

By the owner:

- **A. Compression (b), the runtime directory named by content (c) and
  `modulepreload` links (a).** No bundle, no stripping of comments, no
  minifier: see Left out.
- **B. Build order:** (b), then (c), then (a), each with its tests, docs and
  a measurement (`tasks.md`).

Decided here, with the reason:

1. **The directory is named by the runtime's own hash**, over the names and
   contents of the embedded modules. A deploy that changes only Go code,
   templates or expressions keeps the browser's cached runtime; only a
   framework upgrade changes it. The build value would make every deploy
   download all modules again.
2. **The hash and the served bytes are the same in every mode.** With
   stripping left out, every embedded module (`dev.js` and `debug.js`
   included) is served with the same bytes in development and production
   mode, and the build value takes no mode. So the existing single set,
   `staticAssets()` in `ui/assets.go`, stays the one source for `Assets`,
   the build value, the service worker's lists and the hash, with no cache
   keyed by mode. What differs by mode is unchanged: the development
   attribute on the script element, and the empty lists of the build module
   in development mode.
3. **Compressed:** the runtime modules, `exprs.js`, `pages.js` and the
   stylesheet, at every path they are served at. **Not compressed:** the
   worker script and the build module (rebuilt on every request, a few
   hundred bytes to a few KB, fetched once per document load), pages and
   endpoint answers (the application's own middleware does that).
4. **Compression runs once per file, on the first request that accepts
   gzip**, and is kept: about 1 ms per module, 50 ms for all 47. Programs
   and tests that never serve gzip pay nothing, and no request waits for
   all files.
5. **The compressed answer's ETag is the SHA-256 of the compressed bytes.**
   gzip output may differ between Go releases, so two instances of one
   build behind a balancer could send different bytes; an ETag derived from
   the plain one would claim a byte identity that does not hold. The
   directory hash stays over the uncompressed bytes.
6. **Development mode uses the directory too.** One code path; the runtime
   does not change while a process runs.
7. **A missing hashed name answers 404 with `Cache-Control: no-store`**:
   another runtime HASH, an unknown or deeper name in the directory, an
   old stylesheet hash. The binary holds only the current files: answering
   another name with them would mix two runtimes in one page and store the
   wrong content under that name for a year. `http.NotFound` sends no
   `Cache-Control`, so without `no-store` a CDN or shared cache may keep the
   404 of a new hashed URL for minutes after a rollout.
8. **`exprs.js` and `pages.js` stay revalidated** (`no-cache`, ETag), served
   in the directory because `runtime.js` imports them by relative names.
   They change with each build and differ per tree; with the preload links
   their two conditional requests start while the HTML is parsed, so a hash
   of their own (which the runtime would have to learn from an attribute)
   would save little.
9. **The plain paths keep answering** with the same bodies, compressed when
   accepted, revalidated on every use. Nothing that names them breaks:
   tools, the end-to-end pages of `browser/*_e2e_test.go` that write their
   own script element with `/_templstack/runtime.js`, `serviceWorker.js`
   importing `./workerCache.js`, the removing worker importing
   `./workerRemove.js`.
10. **A start-up module that fails reloads once** (Decision 14).
11. **The preload list is read from import statements outside comments**
    of the embedded modules (Decision 15), the same in both modes, with the
    nonce and without `crossorigin` (Decision 16).
12. **No `Link: rel=modulepreload` response header.** Under a nonce-based
    policy (`script-src 'nonce-N' 'strict-dynamic'`, as `examples/csp`) a
    preload from a header carries no nonce and is blocked; the elements in
    the head carry it.

## Context

See `proposal.md`, Why. Current state, read from the code:

- `browser/embed.go:11` embeds 47 files by an explicit list.
  `ui/assets.go:108-122` reads every `*.js` of them once (`staticAssets`);
  `:183-198` serves each at `/_templstack/NAME` with `Cache-Control:
  no-cache`, a strong ETag (SHA-256 of the body) and `http.ServeContent`
  (304, `HEAD`, ranges). Nothing is compressed.
- Unknown names get `http.NotFound` (`ui/assets.go:186`, `ui/styles.go:101`),
  which sets no `Cache-Control`.
- `exprs.js` and `pages.js` are generated per route tree and chosen by the
  request's handler (`ui/treeserve.go:167-177`); a hand-mounted
  `ui.Assets()` in a program with trees serves an empty table and `null`.
- `ui.Scripts()` (`ui/render.go:241-259`) writes
  `render.RuntimeScriptStart` (`internal/render/markerparse.go:24`), which
  the test helpers also use to find the element.
- The runtime finds its own script element by comparing each element's
  resolved `src` with `new URL("./runtime.js", import.meta.url)`
  (`browser/bind.js:242`); `serverUrl` (`browser/procedure.js:20`)
  resolves absolute paths only. So the runtime works from any directory.
- `boot` (`browser/runtime.js:505-588`) imports `pages.js`, `exprs.js`, then
  `navigate.js`; a failed `exprs.js` rejects `boot` (`templstack: start
  failed`), a failed `navigate.js` is reported (`navigation is not
  available`). The stale-page reload (`browser/stale.js:52-108`) has a loop
  stop (`mayReload`: at most 2 reloads per minute, not without
  `sessionStorage`) and asks a leave guard (`decide`).
- The build value (`ui/build.go:35-48`, `currentBuild`) hashes every
  module's name and ETag from `staticAssets()`, `exprs.js` and `pages.js` of
  every tree, and the program digest.
- The service worker's build module (`ui/serviceworker.go:191-233`) lists
  every embedded module, `exprs.js` and `pages.js` as `runtimeFiles` with
  their integrity; `browser/workerCache.js` serves them to pages of its
  build only, matching by path.
- The stylesheet already has a content-named URL with `immutable`
  (`ui/styles.go:92-118`), the model for (c).
- `modulepreload` links do not count for the head digest
  (`ui/head.go:384`).
- Changes on other branches add browser modules (`add-lasting-streams`:
  `streamRestart.js`; `add-live-shards`: a live connection module and a
  digest module), and a fix named `early-submit` changes what the runtime
  does when the navigation module fails to load. So module lists and counts
  are computed, never written as constants, and the reload-once rule is
  reconciled with `early-submit` at build time (`tasks.md`).

## Measurements (baseline)

Scripts and raw output: `.templstack/plan-bundle/` (`graph.mjs`,
`measure.sh`, `proxy.mjs`, `probe.mjs`, `browser.sh`, `links.mjs`,
`gzbench/`, `strip/`, `*.out`). Not committed. Taken on 2026-12-13 at
commit `42f43482`; the line now being released is at `b9f43c8e`, so the
first task measures that base again with the method of the repeats.

### The start-up graph

Static imports from `runtime.js`, breadth-first (the browser asks for a
module when its first importer has arrived and been parsed):

| Level | Modules |
| --- | --- |
| 1 | `runtime.js` |
| 2 | 21: `expr dom morph bind effectMarker appEvents busy current prefetch shardMarker keep shardRequest shardRefresh shardTiming transition stale upload optimistic reactive procedure wire` |
| 3 | 9: `handlers model triggers refs form guard urlState policy stream` |
| 4 | 2: `options leave` |

Then `boot` imports, after the static graph has run: `exprs.js` and
`pages.js` together (one level), then, after `exprs.js`, `navigate.js` and
its graph (three levels, 9 modules: `navigate`; `navigateApi
navigateHistory navigatePage navigateRules`; `getForm noscript snapshot
keepPage`). On demand: `dev.js` and `debug.js` (development mode),
`workerRegister.js` (pages under a service worker, after the load event).
Never in a page: `workerCache.js`, `workerRemove.js`.

### Requests and bytes

| | Requests | Raw | gzip (per file) |
| --- | --- | --- | --- |
| Static graph of `runtime.js` | 33 | 292,575 B | 104,839 B |
| `exprs.js`, `pages.js` (counter; forms) | 2 | 541 B; 638 B | |
| `navigate.js` graph | 9 | 111,082 B | 36,727 B |
| **Production page start** | **44** | **403,657 B + generated** | **141,507 B** |
| Development adds `dev.js`, `debug.js` | +2 | 6,235 B | 2,829 B |
| All 47 embedded files | | 418,023 B | 146,741 B |

- Sequential fetch levels after the HTML: 4 + 1 + 3 = **8**. Over HTTP/1.1
  with six connections, level 2 alone (21 modules) takes 4 rounds, so
  about 12 rounds.
- Wire bytes in Chrome, first visit: 417,398 B (bodies and headers).
- Second visit: the same 44 requests, each answered 304, 13,200 B of
  headers, in the same 8-level waterfall.
- Embedded size: 418,023 B in a 12,551,751 B binary (`examples/counter`),
  3.3 %.
- The counter page: 1,468 B.

### Time in headless Chrome

`examples/counter` behind a proxy that simulates each option, Chrome's
emulated per-request latency, median of 5 runs, time until
`data-templstack="ready"` (first visit / second visit, ms):

| Option | Local | LAN: 2 ms, 100 Mbit/s | Slow link: 10 ms, 20 Mbit/s |
| --- | --- | --- | --- |
| **Today** | **72 / 62** | **96 / 78** | **292 / 170** |
| (b) gzip | 63 / 57 | 82 / 79 | 199 / 173 |
| (a) preload | 54 / 48 | 76 / 58 | 237 / 146 |
| (a) + (b) | 65 / 55 | 96 / 81 | 164 / 145 |
| (a) + (b) + (c) | 63 / 43 | 66 / 43 | 150 / 53 |

Limits: the latency is added per request, not per TCP round trip; the
proxy adds its own time; differences below about 10 ms are noise. Firefox
and Safari were not measured. The repeats run without the proxy, so the
first task measures the base again without it.

### Repeats without the proxy

`examples/counter` outside development mode, served directly, Chrome over
the DevTools protocol (`.templstack/bundle/measure.sh` and `probe.mjs`, not
committed). Requests and wire bytes are those below `/_templstack/` with a
`transferSize` above 0; they do not depend on the emulated link. Times are
taken in one sitting at the end (`tasks.md` 5.2).

| Commit | First visit | Second visit | Page |
| --- | --- | --- | --- |
| `b9f43c8e` (base) | 44 requests, 417,866 B | 44 requests (304), 13,200 B | 1,468 B |
| (b) compression | 44 requests, 154,063 B | 44 requests (304), 13,200 B | 1,468 B |
| (b) + (c) runtime directory | 44 requests, 154,063 B | 2 requests (`exprs.js`, `pages.js`, 304), 600 B | 1,501 B |
| (b) + (c) + (a) preload | 44 requests, 154,063 B | 2 requests (`exprs.js`, `pages.js`, 304), 600 B | 5,394 B (839 B gzip) |
| `8d1b23cd` (second-round base: 45 embedded start-up modules) | 47 requests, 437,692 B | 47 requests (304), 14,100 B | 1,499 B (554 B gzip) |
| `8d1b23cd` + (b) + (c) + (a), 46 preload links | 47 requests, 162,496 B | 2 requests (`exprs.js`, `pages.js`, 304), 600 B | 5,715 B (874 B gzip) |

### Times without the proxy

Taken in one sitting on 2026-12-13 after every test run, load average 3.9
before and 2.3 after (`uptime`), one browser at a time. Median of 5 runs,
time until `data-templstack="ready"`, first visit / second visit, ms;
links emulated per request in Chrome as above.

| State | Local | LAN: 2 ms, 100 Mbit/s | Slow link: 10 ms, 20 Mbit/s |
| --- | --- | --- | --- |
| `b9f43c8e` (base, 44 requests) | 56 / 56 | 100 / 74 | 281 / 169 |
| `8d1b23cd` (second-round base, 47 requests) | 49 / 49 | 94 / 73 | 288 / 171 |
| (b) + (c), on `8d1b23cd` | 54 / 42 | 80 / 47 | 199 / 67 |
| (b) + (c) + (a), on `8d1b23cd` | 46 / 38 | 67 / 45 | **146 / 50** |
| same, without the deepest level's links (`getForm.js`, `noscript.js`, `snapshot.js`, `keepPage.js`) | 51 / 41 | 66 / 42 | 157 / 51 |

The expectation holds: 47 requests and 162 KB on a first visit, 2
conditional requests (600 B) on a second, the slow link at 146 ms first and
50 ms second. The full preload list is not slower than the shorter one (the
difference is within the noise), so it stays.

### How the modules use `import` and `export`

- 152 named imports and 6 named re-exports (`export { a } from "./x.js"`),
  all relative, each on one line. No default export, no `export *`, no
  `import * as`, no side-effect-only import in the embedded modules.
- 6 dynamic imports, each of one literal: `runtime.js` (`exprs.js`,
  `navigate.js`, `pages.js`, `dev.js`, `workerRegister.js`), `bind.js`
  (`debug.js`).
- No top-level `await`; `import.meta.url` in `bind.js` and `procedure.js`;
  4 import cycles; 27 top-level names declared in two or more modules.

## Left out

### (d) One bundled file

- Would save: first visit 44 → 3 requests; estimated 30 to 60 ms on the
  slow link after (a), (b), (c); nothing measurable on a LAN; nothing on a
  second visit.
- A linker without a JavaScript parser must handle the 27 clashing names,
  the 4 cycles, `import.meta.url` in `bind.js` (the runtime would find no
  element with its own URL, so no token, and bind nothing), the generated
  `exprs.js` importing `expr.js` (two copies would split navigation state),
  and dynamic imports of modules that share state with the bundle. The
  node tests import single modules, so the end-to-end suite would have to
  run twice. Estimated 400 to 600 lines.

### (e) Stripping comments and indentation

Dropped by the owner. Measured, so it can be reopened:

- Saves on a first visit only (after (c) a second visit fetches nothing):
  the start set goes from 141,507 B to 73,627 B compressed (403,657 →
  214,952 B raw), keeping line breaks; dropping empty lines saves 1,267 B
  more. Estimated 25 ms on the slow link (68 KB at 2.5 MB/s), never
  measured in a browser.
- Costs: a second representation of the runtime (production bytes differ
  from development, per-mode served sets, hashes and build values), a
  scanner without a parser that can misread a regular expression after `)`
  or a division after `}`, `++` or `--`, a new package, and a second node
  test run against the stripped copy.
- A prototype (`.templstack/plan-bundle/strip/`) stripped all 47 modules in
  7.5 ms with equal line counts; `node --check` passed on each; the node
  suite on the copy passed 1,359 of 1,360 tests (the failure reads
  `../ui/assets.go` outside the copy). The survey found no block comment
  and no template literal across lines.

### Minifying with renaming

esbuild `--minify` makes the start set 42,911 B compressed as one file. It
needs a parser or a dependency, and makes production errors unreadable.

## Goals / Non-Goals

**Goals:**

- A second visit sends no request for a runtime module.
- A first visit transfers the runtime compressed and fetches every
  start-up module in parallel with the HTML.
- A deploy across framework versions never leaves a cached 404, and a page
  whose dynamic start-up module is gone reloads into the new runtime.
- No change to the build value rule or the stale check; no new dependency;
  no build step; no growth of the binary.

**Non-Goals:**

- Compressing pages or endpoint answers; brotli (not in the standard
  library).
- Loading one navigation driver only: `navigate.js` imports both
  `navigateApi.js` and `navigateHistory.js` (about 6 KB compressed). A
  later change can import the driver dynamically; the preload list then
  follows by itself.
- Moving the content-named modules from `runtimeFiles` to `buildFiles` in
  the service worker.

## Decisions

### Compression (b)

13. One answer function serves the modules, `exprs.js`, `pages.js` and the
    stylesheet: it takes the file and the `Cache-Control` value and chooses
    the representation.
    - `Accept-Encoding` is read token by token: `gzip` or `*` with a weight
      other than 0, any case, white space allowed.
    - The compressed copy is built once per file (`sync.OnceValue`), at the
      best level, and kept only when shorter (`pages.js` of
      `export default null;` is 22 B, 51 B compressed). Its ETag is the
      SHA-256 of the compressed bytes (Decision 5).
    - `If-None-Match` is compared with the ETag of the representation being
      sent; a list holding both ETags matches either.
    - Every answer of these files carries `Vary: Accept-Encoding`,
      compressed or not.
    - `Content-Length`, `HEAD` and ranges: `http.ServeContent` on the
      chosen representation's bytes, so a range selects compressed bytes,
      as HTTP defines for `Content-Encoding`.
    - The service worker precaches through `fetch`, which decodes; its
      cache holds the plain content, and integrity covers it.
    - An application's compression middleware must skip answers that carry
      `Content-Encoding` (`docs/server.md`).

### Runtime directory (c)

14. **The directory and its answers.**
    - `runtime-HASH`, HASH the first 12 bytes in hex of a SHA-256 over every
      embedded module's name and ETag, sorted, from `staticAssets()`: the
      stylesheet's form (`styles-HASH.css`, 24 digits).
    - Routing: `runtime-HASH/NAME` with the current HASH and one segment;
      `exprs.js` and `pages.js` go through the same per-tree choice as at
      the plain path (`exprsFor`, `pagesFor`), so tree isolation, the empty
      answers of a hand-mounted `ui.Assets()` and `ui.Hosts` apply
      unchanged. Every other name: 404 with `no-store` (Decision 7).
    - Build value and stale check: unchanged.
    - Service worker: `runtimeFiles` and `integrity` name the directory
      URLs, the ones pages and preload links request. The worker code is
      unchanged; it matches by path.
    - `ui.Scripts()` writes `src="/_templstack/runtime-HASH/runtime.js"`;
      `internal/render` finds the element by the prefix
      `<script type="module" src="/_templstack/runtime-`. Tests share one
      pattern for the element.
15. **Two runtimes during a rollout.** HASH changes only with the
    framework's runtime; an application deploy that does not upgrade the
    framework keeps it, so this case is rare. When it happens:
    - Behind a balancer that routes each request on its own, every one of
      the ~44 module requests of a page may reach either version; during
      the rollout nearly every first visit to a page of one HASH meets a
      404 for some module of it. So a framework upgrade behind a balancer
      needs session affinity or a cut-over (all instances switch at once);
      `docs/serviceworker.md` and `docs/reference.md` say so.
    - `no-store` on the 404 keeps a shared cache from serving it after the
      rollout.
    - A failed static import (`runtime.js` or a module it imports
      statically) stops the module graph before any code runs: no retry is
      possible from inside. The page stays plain HTML: links load
      documents, forms submit as without JavaScript, and the next document
      load gets a runtime that exists.
    - A failed dynamic start-up import (`exprs.js`, `pages.js`, the
      navigation module) happens while the runtime runs: it reloads the
      document once through `decide` of `browser/stale.js` with a loop stop
      of its own (`reloadForGone`: one reload a minute, kept apart from
      the stale page's two, none without `sessionStorage`; the leave guard
      asks first; a hidden page waits until it is shown; a page whose
      document load is under way does not reload). When the stop refuses,
      it goes on as today with the failure's own report and none of the
      stop's (no bindings after `exprs.js` and `start failed`, documents
      for links after `navigate.js` and `navigation is not available`). `dev.js`, `debug.js` and `workerRegister.js` do not
      reload: their features are not needed to show the page.
    - `early-submit`, on another branch, changes the runtime's answer to a
      failed navigation module (a redirect answer then loads its
      destination as a document); the builder reconciles both at build
      time: reload once first, the redirect rule while the reload is
      refused.

### Preload (a)

16. **The list.**
    - Computed once at start: starting at `runtime.js`, the modules its
      import and re-export statements name, transitively, then the boot
      imports named in `runtime.js`'s `modules` object other than `dev.js`
      and `workerRegister.js` (today `exprs.js`, `pages.js`, `navigate.js`)
      and their static graphs, breadth-first. `exprs.js` imports `expr.js`,
      already in it. Today 43 links; tests compute the expected list from
      the files, never a count.
    - Statements are read outside comments: a line comment or block
      comment holding `from "./x.js"` adds no link. A test counts the
      `from "./` and `import("./` occurrences outside comments in each module
      and fails when the reader finds fewer, so a future multi-line import
      cannot silently drop a link.
    - Not in it: `runtime.js` (the script element loads it), `dev.js` and
      `debug.js` (development, on demand), `workerRegister.js` (pages under
      a worker, after the load event), `workerCache.js`, `workerRemove.js`
      (worker only). The same list in development mode.
    - "Loaded equals preloaded" holds outside development mode and without
      a service worker; development mode adds `dev.js`, a worker adds
      `workerRegister.js`.
17. **The element.** `<link rel="modulepreload" href="/_templstack/runtime-HASH/NAME">`
    with ` nonce="N"` when the render has one, before the script element.
    - Under `'strict-dynamic'` a parser-inserted link without the nonce is
      blocked, so each link carries it (and Decision 12).
    - No `crossorigin`: the modules are same-origin; a module script and its
      imports fetch in CORS mode with credentials `same-origin`, which is
      also what a `modulepreload` without the attribute uses, so the
      browser reuses the preloaded response.
    - Head digest: unchanged, as preload links do not count.
18. **Costs and limits.**
    - Every page carries 3,893 B more for 43 links (5,312 B with a
      24-character nonce; 360 to 377 B if the application compresses its
      pages), also pages fetched for navigation in place. The counter page
      grows from 1,468 B to 5,361 B.
    - A page whose modules are cached pays only these bytes: the preloads
      find the modules in the HTTP cache (immutable) or the worker's cache;
      a navigation in place keeps the head when digests are equal, so it
      inserts no new link.
    - HTTP/1.1 opens six connections per host: the 44 module requests still
      queue in about 8 rounds, but all start while the HTML is parsed
      instead of after 8 dependency levels. They compete with the page's
      other requests: `docs/styles.md` advises `@ui.Styles()` before
      `@ui.Scripts()`. The last measurement compares the full list with a
      shorter one (without the deepest level).

### What an application sees

19. - The script element's `src` and the preload links change; the plain
      paths keep answering. Paths below `/_templstack/` are not an
      interface (`docs/reference.md`; two applications were told already).
    - A CDN or proxy rule that caches the runtime directory for long must
      not override `no-cache` on `exprs.js` and `pages.js` there, nor cache
      its 404s (`docs/reference.md`).
    - A framework upgrade behind a balancer: session affinity or a
      cut-over (Decision 15).
    - Content security policy: unchanged for `'self'`, for a nonce with
      `'strict-dynamic'`, and for a source path ending in `/_templstack/`.
    - Debugging: the sources are served as they are, in every mode.
    - Binary: unchanged. Memory: about 150 KB of compressed copies.

## Risks / Trade-offs

- [A framework upgrade behind a balancer without affinity breaks first
  visits during the rollout] → Documented requirement of affinity or a
  cut-over; dynamic start-up modules reload once; 404s are never cached.
- [About 15 test files match the script element literally] → One shared
  pattern; the end-to-end pages that write their own element with the
  plain path keep it, and the new end-to-end tests assert the directory
  `src` so they cannot pass through the plain path.
- [An application's compression middleware compresses twice] →
  `docs/server.md`.
- [Small pages grow by about 4 to 5 KB] → Measured above; compressed pages
  pay under 400 B.
- [The reload-once rule meets `early-submit`] → Reconciled at build time
  (`tasks.md`, 3.6).

## Migration Plan

Deploy as usual. A deploy that upgrades the framework behind a balancer:
use session affinity or switch every instance at once. Browsers fetch the
new directory once; old cached plain files expire by their own
revalidation. Rollback: deploy the previous build. No data to migrate.

## Measurements to repeat

On `examples/counter` outside development mode, directly against the
application (no proxy), with `.templstack/plan-bundle/measure.sh` (headers,
sizes) and `.templstack/plan-bundle/probe.mjs` on the three emulated links:
requests and wire bytes of a first and a second visit, and the time until
ready, median of 5. First on the base (`tasks.md` 1.1), then after each
group, and at the end with one more row: the preload list without its
deepest level against the full list. Expected at the end: 44 requests and
about 155 KB on a first visit, 2 conditional requests on a second, the slow
link near 150 ms first and 60 ms second.
