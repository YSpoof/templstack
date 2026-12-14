## ADDED Requirements

### Requirement: Procedures behind middleware
A procedure created by code of a package of a route tree SHALL be served
behind the middleware chain of that package's directory, whatever its name and
however the creating code reaches `ui.NewProcN` (directly, through a wrapper
function, or from a function literal), wherever the browser files handler is
mounted. A procedure created only by code outside every route tree package
SHALL be served without middleware.

#### Scenario: Procedure in a guarded directory
- **WHEN** `admin/procs.go` declares `var Ban = ui.NewProc1("admin.ban", ban)` and a signed-out visitor calls it
- **THEN** the middleware of `admin` answers and `ban` does not run

#### Scenario: Created through a wrapper
- **WHEN** `admin` creates a procedure with `shared.Register("admin.purge", fn)`, a function of a package outside the tree that calls `ui.NewProc1`
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Name not a literal
- **WHEN** `admin` creates a procedure whose name is built from a constant and a variable
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Second mount of the browser files
- **WHEN** a program also mounts `ui.Assets()` at `/_templstack/` on its own mux and a call to `admin.ban` arrives there
- **THEN** the middleware of `admin` runs before `ban`

#### Scenario: Procedure outside the tree
- **WHEN** package `shared`, outside the route tree, declares a procedure at package level
- **THEN** calls reach it without middleware

### Requirement: A procedure of two chains
When the code that created a procedure belongs to packages of two different
chains, the program SHALL panic at start-up with a message naming the
procedure and the import paths of both directories' packages. Packages whose
chains hold the same middleware SHALL count as one chain. When the panic is
recovered, as for a procedure created while serving a request, every call
of the procedure SHALL get 500.

#### Scenario: Two chains
- **WHEN** a function of `public`, which has middleware `Log`, creates a procedure on behalf of `admin`, which has `RequireAdmin`, from `admin`'s package initialization
- **THEN** the program panics while starting, naming the procedure, `public` and `admin`

#### Scenario: Panic recovered
- **WHEN** the panic of a procedure of two chains was recovered and the procedure is called
- **THEN** the response is 500 and neither chain's function runs

### Requirement: Order of the call checks and middleware
A call SHALL be checked for its name (404), method (405), content type (415),
cross-origin protection and `X-Templstack-Request` (403) before the middleware
runs, and SHALL have its body read and decoded (413, 400) only after the
middleware handed the request on.

#### Scenario: Forged call
- **WHEN** a cross-site browser request calls `admin.ban`
- **THEN** the response is 403 and the middleware does not run

#### Scenario: Refused call is not decoded
- **WHEN** the middleware refuses a call whose body is not valid JSON
- **THEN** the response is the middleware's, not 400

### Requirement: Values from middleware reach the procedure
`cx.Context()` and `cx.Request()` SHALL be the context and request that the
last middleware handed on, carrying the values middleware set.

#### Scenario: Signed-in user in a procedure
- **WHEN** the middleware of `admin` hands on a request whose context holds the user `u` and `ban` reads it from `cx.Context()`
- **THEN** `ban` receives `u`

### Requirement: Redirects from middleware to a call
A redirect (a 3xx status with `Location`) that middleware answers to a
procedure call SHALL become the procedure redirect answer: 204 with
`X-Templstack-Redirect` holding the location, `Cache-Control: no-store` and no
body; the browser SHALL treat it as a redirect from `cx.Redirect`. The
destination rule SHALL apply; a refused destination SHALL give a 500 without
detail, logged. Another refusal, such as 401 or 403, SHALL be a failed call.

#### Scenario: Signed-out click
- **WHEN** a signed-out visitor clicks a button whose handler calls `Ban.Call(id)` and the middleware answers `http.Redirect(w, r, "/signin", http.StatusSeeOther)`
- **THEN** the response is 204 with `X-Templstack-Redirect: /signin`, the handler stops at the call without a console error, and the sign-in page is shown

#### Scenario: Forbidden
- **WHEN** the middleware answers 403 to a call
- **THEN** the call fails as a rejected request does, and `Failed()` is set
