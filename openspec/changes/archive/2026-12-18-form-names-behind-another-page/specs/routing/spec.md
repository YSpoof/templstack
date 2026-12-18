## MODIFIED Requirements

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers: for a name nothing declares, a name a
guard refuses with `ui.ErrorPage(w, r, 404)` where no page is read, a
procedure, shard, stream or form that fails with `cx.Fail(404)` or
`@ui.Fail(404)` at its endpoint, and a page data request or form post refused
on a path that names no page. A resource is excepted.

#### Scenario: A guard hides a directory's names
- **WHEN** the guard of a directory answers `ui.ErrorPage(w, r, 404)` to a procedure call, resource, shard or stream request, form post or upload hook of a declaration of that directory
- **THEN** the answer has the status, body and every header of the same request to a name nothing declares (`ui` `TestRefusedNameAnswersAsUnknown`)

#### Scenario: A function fails with 404
- **WHEN** a procedure fails with `cx.Fail(404)` or a shard renders `@ui.Fail(404)`
- **THEN** the answer is byte for byte `http.NotFound`'s (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

#### Scenario: A resource fails with 404
- **WHEN** a resource's function fails with `cx.Fail(404)` for one set
- **THEN** the request answers 200 with `[404]` for that set, which only a visitor its guard let through sees (`docs/security.md`)

### Requirement: A malformed request tells no name
Every endpoint that addresses a declaration by name SHALL check, in order:
what reads no declaration, for any name; then the name, the plain 404, also
for a form posted at a page whose chain does not include the form's; then the
chain, the body bounded before it; last what depends on the declaration.
Nothing that reads the declaration SHALL answer before the chain.

#### Scenario: A cross-site request to an unknown name
- **WHEN** a cross-site `POST` reaches `/_templstack/call/nothing.here`
- **THEN** the answer is 403, as for a declared procedure (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A malformed body to a guarded name
- **WHEN** a visitor the guard refuses with `ui.ErrorPage(w, r, 404)` sends a malformed or oversized body, a body of a type the form does not take, or an upload hook a bad token, to a declaration of that directory
- **THEN** the answer is byte for byte that of a name nothing declares; a guard that answers 401 answers 401; a visitor the guard lets through gets 400, 413 or 415 (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A hidden form posted at another page
- **WHEN** a form of a directory whose guard answers 404 is posted at a page whose chain does not include that guard, such as a page behind a sign-in redirect
- **THEN** the answer is byte for byte that of a name nothing declares, and no middleware of that page runs (`ui` `TestFormNameBehindAnotherPage`)

#### Scenario: A middleware reads the body
- **WHEN** a middleware of a procedure, shard, stream or resource reads an oversized body
- **THEN** its read ends at 1 MiB with `*http.MaxBytesError` and the answer is 413 (`ui` `TestEndpointBodyBoundedBeforeTheChain`)

#### Scenario: A page mounted by hand
- **WHEN** a cross-site form post reaches a page mounted with `ui.Page` outside a route tree
- **THEN** the answer is 403 and the page function does not run (`ui` `TestHandMountedFormChecksFirst`)
