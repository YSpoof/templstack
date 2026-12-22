## ADDED Requirements

### Requirement: The canonical path is exported
`ui.CanonicalPath(r)` SHALL return the escaped path, without the query, that
a generated Handler redirects `r` to by "Clean paths first" (status 307; a
navigation in place gets the redirect answer for the same path), and `r`'s own
escaped path when `r` is in its canonical spelling. The request target `*`
SHALL come back unchanged. An empty path (`CONNECT host:port`, an
absolute-form request line without a path) SHALL give `/`. It SHALL read
`r.URL` as the caller left it, so that `CanonicalPath(r) ==
r.URL.EscapedPath()` asks whether `r` is in its canonical spelling, and SHALL
never panic for a request with a URL, a malformed path or raw path included.
It SHALL be an exported name of `ui`.

#### Scenario: Each spelling
- **WHEN** the paths of `browser/testdata/canonical.json` and `GET /%61bout`, `POST //a//b`, `GET /a/../b`, `DELETE /a/./b/`, `GET /caf%c3%a9`, `GET /a%2fb`, `GET /%2e/x` and `GET /_templstack%2fx` are given to `ui.CanonicalPath`, each with the query `?q=%2e`
- **THEN** it returns `/about`, `/a/b`, `/b`, `/a/b/`, `/caf%C3%A9`, `/a%2Fb`, `/%2E/x` and `/_templstack%2Fx`, and the query is in none of them (`ui` `TestCanonicalPath`)

#### Scenario: The path of the redirect
- **WHEN** a generated handler answers 307 to any of those requests
- **THEN** its `Location` is `ui.CanonicalPath(r)` followed by the query as written (`ui` `TestCanonicalPath`, handler `basic.Handler()`)

#### Scenario: A canonical spelling
- **WHEN** `GET /about`, `GET /caf%C3%A9`, `GET /tags/a$b`, `GET /tags/a%24b`, `GET /a%2Fb`, `GET /` and `GET /x/` are given to it
- **THEN** it returns each request's own escaped path, and the generated handler and `ui.Rules` answer none with a 307 to another path (`ui` `TestCanonicalPath`)

#### Scenario: The request target *
- **WHEN** `OPTIONS *` is given to it
- **THEN** it returns `*` (`ui` `TestCanonicalPath`)

#### Scenario: An empty path
- **WHEN** `CONNECT example.com:443`, and `GET http://example.com` and `HEAD http://example.com` as absolute-form request lines without a path, are given to it
- **THEN** it returns `/` for each, and `ui.Rules` hands each on without a 307 (`ui` `TestCanonicalPath`)

#### Scenario: A request with a URL never panics
- **WHEN** it gets a URL whose `Path` is `%zz`, `/%`, `%`, `/a b` with the `RawPath` `/a%2`, `""`, `*` or `/\x00/%00`, or whose `RawPath` is `/%zz`, `/%` or `/%62` for the `Path` `/a`, or whose `Opaque` is `%zz`
- **THEN** it returns, in that order, (`/%25zz`, `/%25`, `/%25`, `/a%20b`, `/`, `/*`, `/%00/%2500`, `/a`, `/a`, `/a`, `/`) without panicking, and a request with no URL panics as in every handler of `net/http` (`ui` `TestCanonicalPathNoPanic`)

#### Scenario: A URL read as left
- **WHEN** it gets the URL with the `Path` `/b` and the `RawPath` `/%62`, and the one with the `Path` `/a` and the `RawPath` `/%62`
- **THEN** it returns `/b` for the first, whose raw path decodes to its path, and `/a` for the second, whose raw path net/url does not take (`ui` `TestCanonicalPathNoPanic`)

#### Scenario: An exported name
- **WHEN** the exported names of package `ui` are listed
- **THEN** `CanonicalPath` is among them (`ui` `TestExportedNames`)

### Requirement: Rules redirects to the canonical path
`ui.Rules` SHALL answer with a 307 redirect exactly when the request's path
is not empty and `ui.CanonicalPath(r)` differs from the escaped path, to that
canonical path plus the query, before any rule or handler sees the request. A
request without a path SHALL reach the handler it wraps untouched.

#### Scenario: A path in another spelling
- **WHEN** `ui.Rules` wraps a handler that never redirects and gets each request of "The canonical path is exported" whose canonical path differs from its escaped path, with the query `?q=%2e`
- **THEN** it answers 307 with `Location` the canonical path followed by `?q=%2e`, and a request without a path gets none (`ui` `TestCanonicalPath`, handler `ui.Rules`)

#### Scenario: A path in its canonical spelling
- **WHEN** it gets a request whose path is in its canonical spelling, or the request target `*`
- **THEN** it does not answer with a 307 to another path (`ui` `TestCanonicalPath`, handler `ui.Rules`)

#### Scenario: A request without a path
- **WHEN** `CONNECT example.com:443`, or an absolute-form `GET` or `HEAD` of `http://example.com`, reaches `ui.Rules`
- **THEN** it is handed on, with no 307 (`ui` `TestCanonicalPath`, handler `ui.Rules`)

### Requirement: The tree is the fallback of a raw-path router
A router of the application's own that matches the raw path SHALL be able to
use the route tree as its fallback by `Serves(r)` and by `ui.CanonicalPath(r)`
of the request as received. A request for which `Serves(r)` is true SHALL go to
the tree. A `GET` or `HEAD` in its canonical spelling that the other handler
does not own SHALL go to the tree, which answers its error page behind its
middleware. Every other request SHALL go to the other handler, so that the
tree's redirect never answers for another spelling of the other handler's
path. A spelling under the other handler's prefix whose canonical form is a
path of the tree SHALL get the tree's redirect to that path.

#### Scenario: A path of the tree
- **WHEN** the other handler owns `/reports` and its subtree, and `GET /books`, `GET /books/7` for a book that does not exist and `GET /_templstack/pages.js` are requested
- **THEN** the tree answers 200 with its page, 404 with its error page, and 200 with the browser file (`examples/routing` `TestLegacy`)

#### Scenario: Another spelling of a path of the tree
- **WHEN** `GET /%62ooks` and `GET /reports/../books` are requested
- **THEN** the tree answers each with a 307 to `/books`, the second although it starts under the other handler's prefix (`TestLegacy`)

#### Scenario: The other handler's own paths
- **WHEN** `GET /reports`, `GET /reports/2024`, `GET /%72eports/2024`, `GET /reports/./2024`, `GET //reports/x` and `POST /%72eports/x` are requested
- **THEN** the other handler answers each, getting the request as sent (`TestLegacy`)

#### Scenario: A path neither has
- **WHEN** `GET /nowhere`, `HEAD /nowhere` and `GET /reports%2Fx`, which the other handler's raw-path router does not own, are requested
- **THEN** the tree answers 404 with its error page, with no body for `HEAD` (`TestLegacy`)

#### Scenario: A request the tree does not take
- **WHEN** `POST /nowhere` and `GET /nowhere/../x` are requested
- **THEN** the other handler answers both: the first is no `GET` or `HEAD`, the second is not in its canonical spelling (`TestLegacy`)

#### Scenario: An absolute-form request line without a path
- **WHEN** `GET http://localhost` is requested
- **THEN** the tree answers 307 to `/`, the canonical form of the empty path, which is the tree's page (`TestLegacy`)
