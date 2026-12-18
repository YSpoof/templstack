## RENAMED Requirements

- FROM: `### Requirement: A form's own body type before its middleware`
- TO: `### Requirement: A form's own body type after its middleware`

## MODIFIED Requirements

### Requirement: A malformed request tells no name
Every endpoint that addresses a declaration by name SHALL check, in order:
what reads no declaration (method, `X-Templstack-Request`, site and origin,
build, body type, a form's `_key`, an upload hook's `_upload`), for any name;
then the name, the plain 404; then the declaration's chain; last what depends
on the declaration (a form's own body type, body size, arguments, an upload
hook's tokens). Nothing that reads the declaration SHALL answer before the
chain.

#### Scenario: A cross-site request to an unknown name
- **WHEN** a cross-site `POST` reaches `/_templstack/call/nothing.here`
- **THEN** the answer is 403, as for a declared procedure (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A malformed body to a guarded name
- **WHEN** a visitor the guard refuses with `ui.ErrorPage(w, r, 404)` sends a malformed or oversized body, a body of a type the form does not take, or an upload hook a bad token, to a declaration of that directory
- **THEN** the answer is byte for byte that of a name nothing declares; a guard that answers 401 answers 401; a visitor the guard lets through gets 400, 413 or 415 (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

### Requirement: A form's own body type after its middleware
A form's own body type, multipart for a form with a file field and URL-encoded
for another, SHALL be answered 415 after the page's chain, for a request the
chain handed on. Before the chain a body of a type the form does not take
SHALL be bounded at `FormBodyBytes`, whatever the form's upload limit, and
not consumed by the framework, so the page's middleware may see it.

#### Scenario: A form in the other encoding
- **WHEN** a URL-encoded body is posted to a guarded form with a file field, or a multipart body to a guarded form without one
- **THEN** the guard answers, as for a name nothing declares; a visitor it lets through gets 415, with and without JavaScript (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: The middleware reads the body
- **WHEN** the page's middleware reads a body over `FormBodyBytes` of a type the form does not take
- **THEN** the read ends at `FormBodyBytes` with `*http.MaxBytesError`, and the submission is answered 415 (`ui` `TestFormWrongBodyTypeAfterTheChain`)
