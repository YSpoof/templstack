# Proposal

## Why

A code module's name is a hash of its directory's import path, computable by
anyone, so a 404 for an unknown code name that differed from a guard's
`ui.ErrorPage(w, r, 404)` refusal of an existing module would reveal that a
guarded directory exists. The build header on every framework 404 was
introduced with the refused-module rule (`2026-12-21-a-refused-module-and-a-hung-navigation`)
and is taken back: it made that difference.

## What Changes

- `page-rendering` MODIFIED "Missing hashed names are never cached": the
  runtime's reserved probe name (`code-` and 24 zeros in the page's runtime
  directory) alone answers 404 with the server's build in `X-Templstack-Page`
  and `Cache-Control: no-store`, before any lookup and any middleware, for every
  method. Every other unknown name under the assets path (an unknown code or
  view name, another runtime hash, an unknown file) answers the plain 404 with
  `no-store` and without the build.
- `routing` MODIFIED "A refused name answers as an unknown name": a code or
  view module refused by its guard with `ui.ErrorPage(w, r, 404)` and an unknown
  name have the same status, body and headers, for GET and HEAD and every other
  method, and carry no `ETag`, `Vary` or `Content-Encoding`; a guard's bare
  `http.NotFound` lacks `no-store`.
- `guarded-code` MODIFIED "Code module served behind its middleware": an
  unknown name answers as above; a method other than GET and HEAD answers that
  404 before the name is looked up and before any middleware runs (no 405, no
  `Allow`).
- `page-views` MODIFIED "Where views are served": the same for `view-X.js`; a
  `POST` is the unknown name's 404, not 405.
- `browser-runtime` MODIFIED "A start-up module that fails to load reloads
  once": the probe asks for the reserved name, which alone names the build; the
  runtime's behaviour is unchanged (first the reserved name, then the module's
  own address judged by status).

## Impact

Specification only: no code, no docs, no tests are changed here. The scenario
"The 404 names the build" keeps its name and now says that the build is on the
probe name alone (its test `TestNotFoundNamesTheBuild` is replaced by
`TestOnlyTheBuildProbeNamesTheBuild`).
