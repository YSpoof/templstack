## MODIFIED Requirements

### Requirement: Error page
A templ component marked `//templstack:error` with the signature
`templ Name(status int)` SHALL render for a path that names no page, with
status 404, for a page whose render fails, with status 500 and no detail
of the failure on the page, and for a page that failed with `ui.Fail`, with
the status it chose, for the requests that ask for a page ("An error answer
follows Accept"): a request without `Accept`, as `uitest`'s `Get` sends, and one that names `text/html` or
`application/xhtml+xml`, as every browser navigation and the runtime's
navigation in place do. Its response SHALL carry the page header, so
in-place navigation shows it, as the requirement "The page header" of
`client-navigation` says; a plain error answer carries none.

#### Scenario: Path that names no page
- **WHEN** an error page exists and `GET /nothing-here` is requested without an `Accept` header
- **THEN** the response has status 404, the error page rendered with `status` equal to `404`, and the page header

#### Scenario: Failing page
- **WHEN** a page's render returns an error with the message `db down`
- **THEN** the response has status 500, the error page rendered with `status` equal to `500`, and no `db down` in it

#### Scenario: Shown in place
- **WHEN** a visitor follows a link to a listed page whose render fails
- **THEN** the error page is shown in place, since its response carries the page header

#### Scenario: Chosen status
- **WHEN** an error page exists and a page renders `@ui.Fail(410)`
- **THEN** the response has status 410, the error page rendered with `status` equal to `410`, and the page header

### Requirement: Endpoints
A function marked `//templstack:handler` with the signature
`func Name(w http.ResponseWriter, r *http.Request, params...)` SHALL serve
the URL a page in its place would have, by the page rule exactly: a path
parameter of the function replaces the file's own segment. It takes
parameters like a page's and no layouts. A path value that does not decode (an
`int` that does not parse, a segment that is empty, `.` or `..`, malformed, or
holding `/`, `\` or NUL once decoded) SHALL NOT reach the handler: it SHALL
answer exactly as a path that names nothing under the same directory (status,
body and every header but `Date`), written behind the middleware that already
ran, for every method and every `Accept`, so that a handler a guard hides and
a name nothing declares answer alike. A segment exactly `%2F` under a
catch-all SHALL name nothing. The generated handler writes it with
`RouteNotFound(templstackNotFound)`. Endpoints
SHALL NOT be in the page list. A page and a handler on one path SHALL be an
error at generation.

#### Scenario: Endpoint with a parameter
- **WHEN** `api/item.go` holds `//templstack:handler` above `func Item(w http.ResponseWriter, r *http.Request, id int)` and `GET /api/7` is requested
- **THEN** `Item` is called with `id` equal to `7` and its response is sent as written, as `posts/post.templ` with `Post(id int)` serves `/posts/{id}`

#### Scenario: Parameter that does not parse
- **WHEN** `GET /api/x` is requested
- **THEN** the response is that of a path that names nothing under the same directory and `Item` is not called

#### Scenario: A value that does not decode
- **WHEN** a handler of a directory with an error page and middleware (`admin`) and one of a directory with neither (`open`) take a catch-all `path []string` and an `int`, and `GET`, `HEAD`, `POST`, a navigation in place and a page data request ask `/admin/files/%2E`, `/admin/files/a%2Fb`, `/admin/files/a%00`, `/admin/files/a/%2F` and `/admin/users/x1`, and the same under `/open`, each with no `Accept`, `text/html` and `*/*`, with and without a guard that refuses
- **THEN** each answer is 404 and equals, in status, body and every header but `Date`, that of `/admin/nothing` or `/admin/users/1/nothing` (`/open/…` for the other), and the values that decode (`/admin/files/a/b`, `/admin/users/7`, `/open/files/a%20b`, `/open/users/7`) reach the handlers (`internal/routes/handlertest` `TestBadHandlerValueAnswersAsUnknown`)

#### Scenario: A segment that is exactly %2F
- **WHEN** `GET /admin/files/a/%2F` is requested with no `Accept` behind a middleware of `admin` that refuses with 403, and then past it with `Accept: text/html` and with `Accept: */*`
- **THEN** the first answers 403 with `admin`'s error page for 403, the second 404 with `admin`'s error page, the third the plain `404 page not found` with `Cache-Control: no-store` (`internal/routes/handlertest` `TestEscapedSlashSegmentNamesNothing`)

#### Scenario: The generated handler
- **WHEN** the handler of a tree with a handler that takes path values is generated
- **THEN** each conversion that fails calls `RouteNotFound(templstackNotFound)` and returns, as the golden file shows (`internal/routes` `TestGolden`, `golden/realhandler`)

#### Scenario: Page and handler on one path
- **WHEN** `about.templ` holds a page and `about.go` a handler
- **THEN** generation fails and names both

### Requirement: Endpoint methods
An endpoint SHALL answer every method unless its directive lists methods, as
`//templstack:handler GET POST`; another method SHALL get 405 with an `Allow`
header naming the listed ones, and also `HEAD` when `GET` is listed, as the
standard mux answers, and `Cache-Control: no-store` unless the route's chain
set a `Cache-Control`. A handler that lists methods SHALL answer another
method with that 405 whatever the path value, a value that does not decode
included, where a path that names nothing answers 404: its pattern is shown,
a documented difference. With a listed method such a value answers as a path
that names nothing.

#### Scenario: Listed methods
- **WHEN** an endpoint is marked `//templstack:handler GET POST` and receives `DELETE`
- **THEN** the response has status 405 and `Allow: GET, HEAD, POST`

#### Scenario: No list
- **WHEN** an endpoint without a method list receives `PUT`
- **THEN** the endpoint is called

#### Scenario: The 405 is not stored
- **WHEN** `POST` and `PUT` ask a handler that lists `GET`, and `PUT` and `DELETE` ask a page, with no `Accept`
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

#### Scenario: A listed handler shows its pattern
- **WHEN** `PUT /open/items/x1` and `PUT /open/items/1/nothing` ask a handler that lists `GET`, and `GET /open/items/x1` asks it with `Accept: */*`
- **THEN** the first answers 405 with `Allow: GET, HEAD` and `no-store`, the second 404, and the third equals `GET /open/items/1/nothing` with `Accept: */*` in status, body and every header but `Date` (`internal/routes/handlertest` `TestListedMethodsShowThePattern`)

### Requirement: Other methods on a page URL
A page URL requested with a method other than `GET` or `HEAD` SHALL answer
405, even when a parameter would not parse, but for a `POST` whose `_form`
names a registered form, which "Generated handler" serves. The 405 SHALL keep
its `Allow` and carry `Cache-Control: no-store` unless the route's chain set
one.

#### Scenario: POST with a bad parameter
- **WHEN** `POST /posts/abc` is requested for a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: The 405 of a page is not stored
- **WHEN** `PUT /` and `DELETE /` are requested
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

## ADDED Requirements

### Requirement: An error answer follows Accept
The failure of a `GET` or `HEAD` that is no page data request SHALL be
answered with the error page only when the request has no `Accept` header, or
when one of the media ranges of its `Accept` lines is `text/html` or
`application/xhtml+xml` with a quality above 0. The lines SHALL be split on
commas, all of them, each range compared without case and exactly (not as a
substring) after its parameters are cut off; its quality is its first `q`
parameter, 1 without one, and a `q` that is no qvalue (`0` or `1` with at
most three decimals, `1` only as `1.000`) names nothing. A comma inside a
quoted parameter value ends the range, which the framework does not
understand: `text/html;foo="a,b";q=0` names `text/html`. Any other request
(`*/*`, `text/*`, `application/json`, an empty header present, `q=0`) SHALL get
the plain answer of the status with `Cache-Control: no-store`. Both forms SHALL
carry `Vary: Accept`, added once, after a `Vary` the chain set, name by name
without case, to every such request, also where there is no error page. One
function SHALL decide it for every error answer, so a name a guard hides and a
name nothing declares answer alike under every `Accept`: a guard's
`ui.ErrorPage`, a path that names nothing, `NoPage`, `ui.Fail`, a page's 500
and the 503 of a done context. A view navigation SHALL get the page as before,
whatever its `Accept`. A page that renders SHALL answer whatever `Accept` says,
and carry no `Vary: Accept`.

#### Scenario: Accept absent or naming HTML
- **WHEN** `GET`, `HEAD` and the runtime's navigation in place ask `/admin/nothing`, a page its guard refuses with `ui.ErrorPage(404)`, a handler its guard refuses and a page whose render fails with `Fail(404)`, with no `Accept`, `text/html`, `TEXT/HTML`, ` text/html `, `application/xhtml+xml`, `text/html, */*;q=0.8`, `text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`, `text/html;level=1;q=0.5`, `text/html;q=0.001`, `text/html;q=1.000`, `text/html;q=1.`, the two lines `application/json` and `text/html`, `text/html;q=0, application/xhtml+xml`, or `text/html;foo="a,b";q=0`
- **THEN** each answer is 404 with `admin`'s error page as `text/html; charset=utf-8` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: Accept naming no HTML
- **WHEN** the same four addresses are asked with `text/html;q=0`, `text/html ; Q=0.000`, `text/html;q=abc`, `text/html;q=2`, `text/html;q=1.001`, `text/html;q=0.0001`, `text/html;q=-1`, `text/htmlx`, `text/html/x`, `*/*`, `text/*`, `application/json`, `image/avif,image/webp,*/*`, an empty `Accept`, `,;,=,`, or the two lines `application/json` and `*/*`
- **THEN** each answer is the plain 404 with `Cache-Control: no-store` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: A page that fails with 500
- **WHEN** a page whose render fails with 500 is asked with each `Accept` of the two scenarios above
- **THEN** the answer is 500 with the error page for the first and the plain 500 with `Cache-Control: no-store` for the second, `Vary` holding `Accept` for both (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: A page that renders
- **WHEN** a page that renders is asked with `Accept: application/json`
- **THEN** the answer is 200 with the page and `Vary` does not hold `Accept` (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: The comma split and a long header
- **WHEN** an `Accept` holds 10000 ranges `application/json;a=b;c=d` and then `text/html`
- **THEN** it names HTML (`ui` `TestAcceptsHTML`)

#### Scenario: A code module a guard refuses
- **WHEN** a code module its guard refuses with `ui.ErrorPage(w, r, 404)` and a code name no module has are asked with `GET` and `HEAD`, under each `Accept` above
- **THEN** both answers are the 404 of the same status, body and headers but `Date` (`ui` `TestCodeModuleAnswersAlikeUnderAccept`)

#### Scenario: Vary is appended
- **WHEN** a middleware set `Vary: Cookie` and a path that names no page, a guard's refusal and a page's 500 are asked with `GET` and `HEAD`, with `text/html` and `*/*`
- **THEN** the lines of `Vary` are `Cookie` and `Accept`, `Accept` once; with no error page in the tree a path that names no page has `Vary: Accept` alone (`ui` `TestVaryAcceptAppended`)

#### Scenario: Vary names Accept once
- **WHEN** the `Vary` of an answer already names `Accept` in any case, among other names or in another line (`Accept, Cookie`, `accept`, `Cookie` and ` ACCEPT `)
- **THEN** it is left as it is (`ui` `TestVaryAcceptNamedOnce`)

#### Scenario: A view navigation
- **WHEN** a view navigation with no `Accept`, and with `Accept: */*`, is made to a path that names no page, to a page its guard refuses with `ui.ErrorPage(404)` and to a page that ends in `NoPage`
- **THEN** each answer is 404 with the error page in place, the three equal in status, body and every header but `Date` (`ui` `TestViewNavigationToNoPageAnswersAlike`)

#### Scenario: A render that ends past its deadline
- **WHEN** a path that names no page and a page that ends in `NoPage` are asked with a context whose deadline passed
- **THEN** each answer is 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)
