## MODIFIED Requirements

### Requirement: Missing hashed names are never cached
A request below `/_templstack/` that names another runtime HASH, a deeper
path or an unknown name in the runtime directory, or a stylesheet hash that
is not the current one, SHALL be answered 404 with `Cache-Control:
no-store`, so no cache keeps the 404 of a name a newer server will serve. That
404 SHALL carry the server's build in `X-Templstack-Page`, as a page answer
does, for a `GET` and a `HEAD` alike: the runtime tells from it a code module
of another build from one a middleware refused (browser-runtime, "A start-up
module that fails to load reloads once"). The body is `http.NotFound`'s.

#### Scenario: Old or future runtime
- **WHEN** a request names a HASH that is not the current runtime's
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Unknown name in the directory
- **WHEN** `/_templstack/runtime-HASH/none.js` or `/_templstack/runtime-HASH/a/dom.js` is requested with the current HASH
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Old stylesheet
- **WHEN** a request names a stylesheet hash that is not the current one
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: The 404 names the build
- **WHEN** a `GET` and a `HEAD` ask for the module of a tree under another runtime's HASH, for `code-` and 24 zeros in the current runtime directory (a code name this build lacks, the runtime's build probe), for the same name under another runtime's HASH, and for `none.js` in the current directory
- **THEN** each answer is 404 with `Cache-Control: no-store` and `X-Templstack-Page` holding the server's build (`ui` `TestNotFoundNamesTheBuild`)
