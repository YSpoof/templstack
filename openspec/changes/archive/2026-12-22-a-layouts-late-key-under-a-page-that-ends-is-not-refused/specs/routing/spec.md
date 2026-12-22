## MODIFIED Requirements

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

#### Scenario: After http.StripPrefix
- **WHEN** a handler mounted behind `http.StripPrefix("/app", ...)` is given `GET /app/about`, `/app/%61bout`, `/app/a%2Fb/c`, `/app/a%2fb/c`, `/app//a//b`, `/app/x/`, `/app/a/../b` and `/app`, each with the query `?q=%2e`, and `ui.CanonicalPath` reads the request the prefix was cut from, and the generated handler of a tree is mounted behind the same prefix
- **THEN** the stripped escaped paths are `/about`, `/%61bout`, `/a%2Fb/c`, `/a%2fb/c`, `//a//b`, `/x/`, `/a/../b` and `""`, and it returns `/about`, `/about`, `/a%2Fb/c`, `/a%2Fb/c`, `/a/b`, `/x/`, `/b` and `/`, the path of the stripped request, without the prefix; where the tree answers 307 its `Location` is that path followed by the query as written, and where it does not, the path is the stripped escaped path itself (`ui` `TestCanonicalPathAfterStripPrefix`)
