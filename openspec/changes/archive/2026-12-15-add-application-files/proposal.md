# Proposal

## Why

An application's own public files (its JavaScript modules, CSS, images,
fonts, audio) have no helper today: the guides tell the author to mount an
`http.FileServer` beside the generated `Handler()` and to list plain paths in
the service worker's `PublicFiles`. Such files are revalidated or cached by
guesswork, and a deploy that changes one has no address of its own. Only the
framework's own files are fingerprinted (`/_templstack/runtime-HASH/`,
`styles-HASH.css`).

## What Changes

- New `ui.Files(path, fsys) *FileSet`: a set of public files mounted at
  `path` (`/x/` or `/x/y/`), with `URL(name)` and `ServeHTTP`.
- `URL` gives `PATH + HASH + "/" + name`, HASH 24 hexadecimal digits named
  by the content of the whole set, so relative imports between modules and
  `url(...)` in stylesheets resolve without rewriting a file; in development
  mode the plain `PATH + name`.
- The fingerprinted address is cached for a year (`immutable`), the plain
  one revalidated (`no-cache`); another hash, a missing file, a dot file,
  another spelling of the path, a request outside the set's path answer 404
  with `no-store`; other methods 405.
- Text types are held in memory and sent gzip-compressed when accepted;
  binary types are streamed with range requests; `Content-Type` comes from a
  fixed table, never from the host or by sniffing; `.html` is sent as
  `text/plain`.
- `URL` of a name that names no file panics, so a page that asks for it
  fails as a render failure (500, logged) instead of writing a broken
  address.
- New example `examples/files`, guide `docs/files.md`; the service worker
  guide lists fingerprinted addresses in `PublicFiles`.

## Capabilities

### New Capabilities
- `application-files`: serving an application's own public files under a
  path of its choice with a content fingerprint, long caching and
  addresses for templates and the service worker.

### Modified Capabilities

## Impact

- Code: `ui/files.go` (new), tests in `ui/files_test.go`.
- Example: `examples/files` (a package of its own for the embedded files,
  an outer `http.ServeMux` in `main.go`).
- Docs: `docs/files.md` (new), `docs/serviceworker.md`; one-line pointers in
  `docs/routing.md`, `docs/reference.md`, `docs/security.md`,
  `docs/navigation.md` are left to the integrator.
- No new dependency, no build step.
