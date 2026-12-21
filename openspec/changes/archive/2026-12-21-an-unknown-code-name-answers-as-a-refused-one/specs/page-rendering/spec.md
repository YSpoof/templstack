## MODIFIED Requirements

### Requirement: Missing hashed names are never cached
A request below `/_templstack/` that names another runtime HASH, a deeper
path or an unknown name in the runtime directory (an unknown code or view
name, a file the runtime lacks), or a stylesheet hash that is not the current
one, SHALL be answered 404 with `Cache-Control: no-store`, so no cache keeps
the 404 of a name a newer server will serve. The body is `http.NotFound`'s,
and that 404 SHALL carry no `X-Templstack-Page`: the same status, body and
headers as the 404 of a guard's `ui.ErrorPage(w, r, 404)` for an existing
code or view module (routing, "A refused name answers as an unknown name"). The
one exception is the runtime's reserved build probe name, `code-` and 24 zeros
in the current runtime directory, which no module has: for every method, before
any lookup and any middleware, it SHALL be answered 404 with `Cache-Control:
no-store` and the server's build in `X-Templstack-Page`, as a page answer
carries it (browser-runtime, "A start-up module that fails to load reloads
once"). The same name in another runtime's directory, or spelled with an
escape, is an unknown name like any other. The runtime SHALL ask for exactly
that name.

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
- **WHEN** a `GET` and a `HEAD` ask for the reserved probe name in the current runtime directory, for another code name, a view name, `none.js` and the stylesheet of another build, for a code module of another runtime's directory, for the probe name under another runtime's HASH and spelled with `%2E`, and for a missing or escaped file of a `ui.Files` set
- **THEN** every answer is 404 with `Cache-Control: no-store`, and `X-Templstack-Page` holds the server's build on the probe name alone (`ui` `TestOnlyTheBuildProbeNamesTheBuild`)

#### Scenario: The probe answers every method
- **WHEN** the reserved probe name is requested with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` or `PATCH`
- **THEN** each answer is 404 with `Cache-Control: no-store`, the server's build in `X-Templstack-Page` and no `Allow` (`ui` `TestBuildProbeAnswersEveryMethodAlike`)

#### Scenario: The runtime asks for the reserved name
- **WHEN** `browser/code.js` is read
- **THEN** it declares `buildProbe` as the name the server reserves (`ui` `TestBuildProbeNameIsTheRuntimes`)
