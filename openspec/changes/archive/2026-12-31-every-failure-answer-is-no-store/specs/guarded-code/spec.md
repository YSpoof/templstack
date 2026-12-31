## MODIFIED Requirements

### Requirement: Code module served behind its middleware
A request for a code module SHALL be answered only through the whole chain of
its group, from the root's middleware to the group's own. What the chain
answers without handing the request on SHALL be sent as written, a redirect
not translated, but with `Cache-Control: no-store` unless the chain set a
`Cache-Control`, also when the chain writes nothing or only flushes: the
address ends in `.js`, which a shared cache may keep by its name alone, and
would answer the visitors the chain admits with one visitor's refusal. An
answer the chain makes with `ui.ErrorPage` is the framework's failure,
`no-store` whatever the chain set ("Every failure answer is no-store" of `routing`). The
same SHALL hold for a guarded view module. The writer the chain is given SHALL
still be an `http.Flusher` and an `http.Hijacker`, as the one underneath. A
name of no module of the handler's tree, or another tree's module, SHALL get
the plain 404 with `Cache-Control: no-store` and without the server's build,
which is the answer of a guard's `ui.ErrorPage(w, r, 404)` for an existing
module: a module's name is a hash of its directory's import path, which anyone
can compute, so an unknown name and a refused one must answer alike. A method
other than GET and HEAD SHALL get that same 404, before the name is looked up
and before any middleware runs, with no 405 and no `Allow`, so the method
tells nothing. That 404 carries no `ETag`, `Vary` or `Content-Encoding`, which
the module's own answer sets. A guard's bare `http.NotFound` SHALL answer as
the unknown name too.

#### Scenario: Refused visitor
- **WHEN** a visitor the middleware of `admin` refuses with 303 to `/signin` requests the module of `admin`
- **THEN** the answer is that 303 with its `Location`, and holds none of the module

#### Scenario: Unknown name
- **WHEN** `code-` and 24 hexadecimal digits that name no module of the tree are requested, and a guard refuses an existing module with `ui.ErrorPage(w, r, 404)`, for `GET` and `HEAD`, also with `If-None-Match` or `Accept-Encoding: gzip`
- **THEN** both answers are 404 with the same body and the same headers (`Cache-Control: no-store`, no `X-Templstack-Page`, no `ETag`, `Vary` or `Content-Encoding`) (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: Another method
- **WHEN** a code module's address, an unknown name's, one its guard refuses and one its guard hands on, is requested with `POST`, `PUT`, `DELETE`, `OPTIONS` or `PATCH`
- **THEN** every answer is that 404, with no `Allow`, the one its guard hands on included (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`; `ui/internal/codetest` `TestModuleAnswer`)

#### Scenario: A guard's bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer is the unknown name's, status, body and headers, `Cache-Control: no-store` included (`ui` `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)

#### Scenario: Unknown name through a handler
- **WHEN** a code name no module has, or a module's name outside the runtime directory, is requested
- **THEN** the answer is 404 with `Cache-Control: no-store` (`ui/internal/codetest` `TestUnknownModule`)

#### Scenario: The chain's own answer is never stored
- **WHEN** a view's guard redirects to a sign-in page, answers 403, writes nothing or only flushes, for `GET` and `HEAD`
- **THEN** each answer carries `Cache-Control: no-store` alone (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: A Cache-Control of the chain stays
- **WHEN** the guard answers 401 with `Cache-Control: private, max-age=5`, and another request it hands on
- **THEN** the first keeps that header alone and the module is `private, no-cache` (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: The writer a chain sees
- **WHEN** a middleware of a module's chain asserts `http.Flusher` and `http.Hijacker` on its writer
- **THEN** both assertions hold (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)
