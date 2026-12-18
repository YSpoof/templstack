## ADDED Requirements

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers: for a name nothing declares, a name a
guard refuses with `ui.ErrorPage(w, r, 404)` where no page is read, a function
that fails with `cx.Fail(404)` or `@ui.Fail(404)` at its endpoint, and a page
data request or form post refused on a path that names no page.

#### Scenario: A guard hides a directory's names
- **WHEN** the guard of a directory answers `ui.ErrorPage(w, r, 404)` to a procedure call, resource, shard or stream request, form post or upload hook of a declaration of that directory
- **THEN** the answer has the status, body and every header of the same request to a name nothing declares (`ui` `TestRefusedNameAnswersAsUnknown`)

#### Scenario: A function fails with 404
- **WHEN** a procedure fails with `cx.Fail(404)` or a shard renders `@ui.Fail(404)`
- **THEN** the answer is byte for byte `http.NotFound`'s (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

### Requirement: A malformed request tells no name
Every endpoint that addresses a declaration by name SHALL check, in order:
what reads no declaration (method, `X-Templstack-Request`, site and origin,
build, body type, a form's `_key`, an upload hook's `_upload`), for any name;
then the name, the plain 404; then the declaration's chain; last what depends
on the declaration (body size, arguments, an upload hook's tokens).

#### Scenario: A cross-site request to an unknown name
- **WHEN** a cross-site `POST` reaches `/_templstack/call/nothing.here`
- **THEN** the answer is 403, as for a declared procedure (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A malformed body to a guarded name
- **WHEN** a visitor the guard refuses with `ui.ErrorPage(w, r, 404)` sends a malformed or oversized body, or an upload hook a bad token, to a declaration of that directory
- **THEN** the answer is byte for byte that of a name nothing declares; a guard that answers 401 answers 401; a visitor the guard lets through gets 400 or 413 (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

### Requirement: A form's own body type before its middleware
A form's own body type, multipart for a form with a file field and URL-encoded
for another, SHALL be checked after the name and before the page's middleware,
which never sees a body of the wrong type: the one malformed request that
tells a declared form from an unknown one.

#### Scenario: A form in the other encoding
- **WHEN** a URL-encoded body is posted to a form with a file field
- **THEN** the answer is 415 before the page's middleware, while a name nothing declares answers 404 (`docs/security.md`)

### Requirement: A middleware tells a navigation in place
`ui.IsNavigation(r)` SHALL be true for the runtime's navigation in place, a
`GET` or `HEAD` with `X-Templstack-Navigate: 1`, and false for a document
load, a page data request, a view navigation, a form submission and a
procedure call. It reads the method and a header, which any client sends, so
it SHALL NOT decide access.

#### Scenario: Each kind of page request
- **WHEN** a middleware of the page's chain records it for a document load, a `GET` and a `HEAD` navigation, a page data request and a view navigation
- **THEN** it is true for the two navigations alone (`ui` `TestIsDataRequestAndViewNavigation`)
