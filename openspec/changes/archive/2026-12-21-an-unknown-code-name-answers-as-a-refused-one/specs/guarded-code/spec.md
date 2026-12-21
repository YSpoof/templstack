## MODIFIED Requirements

### Requirement: Code module served behind its middleware
A request for a code module SHALL be answered only through the whole chain of
its group, from the root's middleware to the group's own. What the chain
answers without handing the request on SHALL be sent as written, a redirect
not translated. A name of no module of the handler's tree, or another tree's
module, SHALL get the plain 404 with `Cache-Control: no-store` and without the
server's build, which is the answer of a guard's `ui.ErrorPage(w, r, 404)` for
an existing module: a module's name is a hash of its directory's import path,
which anyone can compute, so an unknown name and a refused one must answer
alike. A method other than GET and HEAD SHALL get that same 404, before the
name is looked up and before any middleware runs, with no 405 and no `Allow`,
so the method tells nothing. That 404 carries no `ETag`, `Vary` or
`Content-Encoding`, which the module's own answer sets. A guard's bare
`http.NotFound` lacks the `Cache-Control: no-store` of the framework's 404:
the guard answers `ui.ErrorPage`.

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
- **THEN** its answer is the unknown name's but for `Cache-Control: no-store`, which it lacks (`ui` `TestCodeRefusedWithHTTPNotFoundLacksNoStore`)

#### Scenario: Unknown name through a handler
- **WHEN** a code name no module has, or a module's name outside the runtime directory, is requested
- **THEN** the answer is 404 with `Cache-Control: no-store` (`ui/internal/codetest` `TestUnknownModule`)
