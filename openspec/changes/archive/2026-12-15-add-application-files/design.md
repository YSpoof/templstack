# Design

## Context

The framework fingerprints its own files only (`ui/assets.go`:
`runtimeDir`, `staticAssets`; `ui/styles.go`; `ui/encoding.go`:
`serveFile`, `compress`). An application mounts its files with an outer
`http.ServeMux` beside the generated `Handler()` (docs/routing.md), and the
service worker takes plain paths in `PublicFiles`.

## Goals / Non-Goals

**Goals:**
- One small type, `FileSet`, built from any `fs.FS` (`embed.FS`,
  `os.DirFS`), reusing `newAsset`, `serveFile`, `notFound`,
  `methodNotAllowed`, `refuseDevHost`, `canonicalPath`, `underAssets`.
- Addresses that need no rewriting of the files.

**Non-Goals:**
- Bundling, minifying, rewriting imports, subresource integrity.
- Private files (behind authentication): an endpoint of the application
  serves those.
- Files at fixed names at the site's root (`/robots.txt`, `/favicon.ico`):
  endpoints do that.

## Decisions

- **One hash per set, as a directory.** `PATH/HASH/name`, as
  `runtime-HASH/` does for the runtime's modules: relative imports and
  `url(...)` resolve inside the same hashed directory. A hash per file
  would need every importing file rewritten. Cost: any edit changes every
  address of the set; the guide says to split sets (`/media/` beside
  `/static/`).
- **Hash pass once, lazily** (`sync.OnceValue`): a `fs.WalkDir` that reads
  text files whole (kept as assets) and streams binary files through
  SHA-256. The table it builds (name to ETag and, for text, the asset) is
  also what production serves from: a name not in it is 404, which covers
  missing files, directories and dot files with one lookup.
- **Text versus binary** by a fixed extension table: text types up to
  4 MiB are kept and compressed (gzip through `serveFile`); binary types
  and larger text files are streamed with `http.ServeContent` on the
  opened file. Files must seek: the hash pass fails the set on one that
  does not, rather than reading it whole per request. WebAssembly is
  compressible, so it takes the text path though it is binary.
- **`.html` as `text/plain`** rather than refused: a stray HTML file in a
  directory of assets is harmless as text, and refusing it would make the
  hash pass or `URL` fail for a file nobody links.
- **A failed hash pass** (an unreadable file, a file that does not seek,
  a first-level entry of 24 lowercase hexadecimal digits, ambiguous with
  the hash directory) is an error kept by `sync.OnceValues`: `URL` panics
  with it, requests answer 500 and the error is logged once. A panic
  inside the pass would repeat on every request and drop each connection.
- **Stat before open**: a named pipe is skipped, never opened.
- **One spelling per path, the browsers' one.** `URL` keeps ASCII
  letters, digits and `-._~!$&'()*+,;=:@[]` and escapes every other byte
  in upper case, which is how browsers write a relative reference, so a
  module's import and a stylesheet's `url(...)` reach the address `URL`
  writes. A request's path as sent on the request line must equal that
  spelling (raw bytes, `%28`, lowercase escapes: 404). Names holding
  `%`, `\`, `^`, a backtick, `{`, `|`, `}` or control characters, on
  which browsers differ, are refused.
- **`URL` panics** on a name that is no file: a panic inside a component
  is recovered by the page render (`renderPage`, `recoverPanic`), logged
  with its stack and answered 500 with the error page.
- **Development mode** reads per request, no table, no hash, no ETag for
  binary files, but finds a file only by the exact names of each
  directory's listing, not below a link to a directory: as the hash pass
  walks, so the two modes serve the same names.

## Risks / Trade-offs

- [A rolling update serves two hashes at once] → an old page asking the
  new server for its old hash gets 404; documented: route a client to one
  version for the update (sticky sessions), or let old pages reload.
- [Text files are held in memory] → they are scripts and stylesheets;
  big media take the binary path.
- [`fsys` changing under a running production program] → ETags and the
  hash go stale; documented as unsupported outside development mode.
- [Service worker `PublicFiles` accepts no `%` nor `[]`] → such names
  cannot be precached; documented.
