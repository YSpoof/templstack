# Proposal

## Why

An application reported that a route tree serves a page under other
percent-encodings of its path, 200 without a redirect, and that `Serves`
agrees: `/%73etup` is the setup page, `/%2F` the home page,
`/%5Ftemplstack/exprs.js` and `/_templstack%2Fexprs.js` the browser file.
Middleware still runs, but any rule of the application keyed on the escaped
path (an allowlist by `r.URL.EscapedPath()`, method rules for `/login`) is
bypassed by spelling, and caches see two addresses for one page.

## What Changes

- Each request path has one canonical spelling: the normal form of RFC 3986
  section 6.2.2 per segment (escapes in upper case, escapes of unreserved
  characters decoded, reserved characters raw or escaped left as they are,
  an escaped `.` or `..` segment kept escaped), then cleaned as
  `http.ServeMux` cleans a path. A request in
  another spelling gets the 307 an unclean path gets today, to the canonical
  spelling, query kept, for every method, in one redirect.
- An encoded dot segment stays data, spelled `%2E` per dot (`/x/%2e.` goes
  to `/x/%2E%2E`), as the mux reads it.
- The browser files are matched on the canonical escaped path: an encoded
  slash keeps one segment, so `/_templstack%2Fexprs.js` is not under the
  prefix. A segment that decodes to a slash alone (`/%2F`) names nothing; the
  standard mux would take it for the end of the path.
- `Serves(r)` answers for the canonical spelling.
- `ui.Rules` leaves a path that is not canonical to the handler, as it leaves
  an unclean one. `ui.Assets()` serves its names under their plain spelling
  only, also when mounted alone.
- A typed link refuses the text `/`, which no route serves; a typed text
  `_templstack/x` is one segment and no longer refused.

## Capabilities

### New Capabilities

### Modified Capabilities
- `routing`: "Clean paths first" becomes canonical paths first; "Browser
  files outside the page routes", "Paths judged as escaped", "Link values
  escaped and checked", "Links reach the page they name" and "Order of path
  rules" follow it.

## Impact

`internal/routes/emit.go` (the generated `Handler`, `Serves`,
`templstackFound` and one helper, `templstackCanonical`, replacing
`templstackClean`), `internal/routes/emit_links.go`, `ui/rules.go`,
`ui/assets.go`; every generated `routes_templstack.go` and links file;
`docs/routing.md`, `docs/securityanswers.md`, `docs/security.md`,
`docs/reference.md`. No new public API, no new dependency.
