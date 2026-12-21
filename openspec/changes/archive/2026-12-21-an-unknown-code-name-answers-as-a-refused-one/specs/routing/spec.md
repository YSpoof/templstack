## MODIFIED Requirements

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers: for a name nothing declares, a name a
guard refuses with `ui.ErrorPage(w, r, 404)` where no page is read, a
procedure, shard, stream or form that fails with `cx.Fail(404)` or
`@ui.Fail(404)` at its endpoint, and a page data request or form post refused
on a path that names no page. A resource is excepted. A code module and a page's
view module (`runtime-HASH/code-ID.js`, `view-X.js`) are such names too: the
404 of a name this build lacks and the refusal of an existing module by
its guard's `ui.ErrorPage(w, r, 404)` SHALL have the same status, body and
headers, for every method and with or without a revalidation or gzip request
(no `ETag`, `Vary` or `Content-Encoding` on either). A code module's name is a
hash of its directory's import path, computable by anyone, so a difference
would reveal that a guarded directory exists. For that reason the framework's
404 carries no `X-Templstack-Page` build, but for the runtime's reserved probe
name (page-rendering, "Missing hashed names are never cached"). A guard's bare
`http.NotFound` lacks the `Cache-Control: no-store` of the framework's 404 and
tells the two apart: the docs say to answer `ui.ErrorPage`.

#### Scenario: A guard hides a directory's names
- **WHEN** the guard of a directory answers `ui.ErrorPage(w, r, 404)` to a procedure call, resource, shard or stream request, form post or upload hook of a declaration of that directory
- **THEN** the answer has the status, body and every header of the same request to a name nothing declares (`ui` `TestRefusedNameAnswersAsUnknown`)

#### Scenario: A function fails with 404
- **WHEN** a procedure fails with `cx.Fail(404)` or a shard renders `@ui.Fail(404)`
- **THEN** the answer is byte for byte `http.NotFound`'s (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

#### Scenario: A resource fails with 404
- **WHEN** a resource's function fails with `cx.Fail(404)` for one set
- **THEN** the request answers 200 with `[404]` for that set, which only a visitor its guard let through sees (`docs/security.md`)

#### Scenario: A guard hides a module
- **WHEN** a code module, a view module, and a view module in development mode are refused by their guard with `ui.ErrorPage(w, r, 404)`, and a name no module has is requested, with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` and `PATCH`
- **THEN** the two answers have the same 404 status, body and headers for each method, none carries `X-Templstack-Page`, `ETag`, `Vary` or `Content-Encoding`, and for a method other than `GET` and `HEAD` so does the module its guard would hand on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard that answers a bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer differs from the unknown name's by the missing `Cache-Control: no-store` alone, for `GET` and `HEAD` (`ui` `TestCodeRefusedWithHTTPNotFoundLacksNoStore`)
