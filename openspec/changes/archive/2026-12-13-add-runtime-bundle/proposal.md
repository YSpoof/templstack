# Proposal

## Why

A page of a templstack application loads 44 runtime files at start (42
embedded modules plus `exprs.js` and `pages.js`), 404 KB uncompressed, in a
waterfall eight levels deep, and a second visit sends the same 44 requests
again to get 44 answers 304. On an emulated slow link (10 ms, 20 Mbit/s) the
first load takes about 290 ms and every later visit about 170 ms before the
page reacts (`design.md`, Measurements).

## What Changes

Three steps, built and measured in this order. No bundle, no stripping, no
minifier (`design.md`, Left out, with the numbers).

- **(b) Compression.** The runtime's modules, `exprs.js`, `pages.js` and the
  stylesheet are answered gzip-compressed to a browser that accepts gzip,
  with `Vary: Accept-Encoding`; the compressed answer's ETag is the SHA-256
  of the compressed bytes. Each file is compressed once and kept; nothing
  is added to the binary.
- **(c) Runtime directory.** The assets handler also serves the runtime at
  `/_templstack/runtime-HASH/NAME`, HASH named by the embedded modules'
  content. The modules there are cached for a year (`immutable`);
  `exprs.js` and `pages.js` there are the handler's own, revalidated as
  today. A missing hashed name (an old or future HASH, an old stylesheet
  hash) answers 404 with `Cache-Control: no-store`. `ui.Scripts()` loads
  `runtime.js` from the directory; the modules import each other by
  relative names. The service worker's build module lists the directory
  URLs.
- **Reload once.** When `exprs.js`, `pages.js` or the navigation module
  fails to load at start (a deploy that changed the framework), the
  runtime reloads the document once, through the leave guard of the
  stale-page reload and a loop stop of one reload a minute.
- **(a) Preload.** `ui.Scripts()` writes a `<link rel="modulepreload">`
  for each module of the start-up graph other than `runtime.js`, in the
  runtime directory, with the render's nonce, before the script element.
  The list is computed at start from the import statements of the embedded
  modules.
- The plain paths (`/_templstack/runtime.js` and the others) keep answering,
  revalidated on every use.
- Documented: paths below `/_templstack/` are not an interface; a framework
  upgrade behind a load balancer needs session affinity or a cut-over; a
  CDN rule for the runtime directory must keep `no-cache` on `exprs.js` and
  `pages.js`.
- **BREAKING** (small): the runtime's script element has another `src` and
  is preceded by preload links. A test or tool that matches the literal
  `src="/_templstack/runtime.js"` must match the directory form. A script of
  the application that imports `/_templstack/runtime.js` gets a second copy
  of the runtime, not the one the page runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: compressed framework files; the runtime directory, its
  caching and its 404s; the script element's `src`; preload links.
- `browser-runtime`: a start-up module that fails to load reloads the
  document once.
- `service-worker`: the build module lists the runtime's files at the
  directory URLs; the worker precaches and serves them there.
- `tree-isolation`: a tree's `exprs.js` and `pages.js` in the runtime
  directory follow the same rules as at the plain path.

## Impact

- Code: `ui/assets.go`, new `ui/encoding.go` and `ui/preload.go` (and their
  tests), `ui/render.go` (`Scripts`), `ui/styles.go`,
  `ui/serviceworker.go`, `internal/render` (finding the runtime's script
  element), `browser/runtime.js` and `browser/stale.js` (reload once),
  tests that match the script element (about 15 files under `ui/`,
  `internal/`, `examples/`).
- Docs: `docs/reference.md`, `docs/security.md`, `docs/serviceworker.md`,
  `docs/server.md`, `docs/styles.md`.
- Binary: unchanged. Memory: about 150 KB for the compressed copies. CPU:
  about 1 ms per file, once.
- No new dependency (`compress/gzip` of the standard library).
