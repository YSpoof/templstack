## MODIFIED Requirements

### Requirement: An error answer follows Accept
The failure of a `GET` or `HEAD` that is no page data request SHALL be
answered with the error page only when one of the media ranges of its
`Accept` lines is `text/html` or `application/xhtml+xml` with a quality above
0. The lines SHALL be split on
commas, all of them, each range compared without case and exactly (not as a
substring) after its parameters are cut off; its quality is its first `q`
parameter, 1 without one, and a `q` that is no qvalue (`0` or `1` with at
most three decimals, `1` only as `1.000`) names nothing. A comma inside a
quoted parameter value ends the range, which the framework does not
understand: `text/html;foo="a,b";q=0` names `text/html`. Any other request
(none, as Go's `http.Client` and other programs send it, `*/*`, `text/*`,
`application/json`, an empty header present, `q=0`) SHALL get the plain answer
of the status with `Cache-Control: no-store`. Both forms SHALL
carry `Vary: Accept`, added once, after a `Vary` the chain set, name by name
without case, to every such request, also where there is no error page. One
function SHALL decide it for every error answer, so a name a guard hides and a
name nothing declares answer alike under every `Accept`: a guard's
`ui.ErrorPage`, a path that names nothing, `NoPage`, `ui.Fail`, a page's 500
and the 503 of a done context. A view navigation SHALL get the page as before,
whatever its `Accept`. Only a `GET` or `HEAD` whose `Accept` names HTML and a
request shaped as a view navigation (a `POST` with the request, data,
navigation and frame headers) SHALL get the page; every other request (a
`POST` that is not shaped as a view navigation, `PUT`, `DELETE`, `PATCH`,
`OPTIONS`, any other method), at a path that names no page too, SHALL get the
plain answer of the status with `Cache-Control: no-store` whatever its
`Accept` names, the same answer as without the header. A page that renders
SHALL answer whatever `Accept` says, and carry no `Vary: Accept`.

#### Scenario: Accept absent or naming HTML
- **WHEN** `GET`, `HEAD` and the runtime's navigation in place ask `/admin/nothing`, a page its guard refuses with `ui.ErrorPage(404)`, a handler its guard refuses and a page whose render fails with `Fail(404)`, with `text/html`, `TEXT/HTML`, ` text/html `, `application/xhtml+xml`, `text/html, */*;q=0.8`, `text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`, `text/html;level=1;q=0.5`, `text/html;q=0.001`, `text/html;q=1.000`, `text/html;q=1.`, the two lines `application/json` and `text/html`, `text/html;q=0, application/xhtml+xml`, or `text/html;foo="a,b";q=0`
- **THEN** each answer is 404 with `admin`'s error page as `text/html; charset=utf-8` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: Accept naming no HTML
- **WHEN** the same four addresses are asked with no `Accept` header, `text/html;q=0`, `text/html ; Q=0.000`, `text/html;q=abc`, `text/html;q=2`, `text/html;q=1.001`, `text/html;q=0.0001`, `text/html;q=-1`, `text/htmlx`, `text/html/x`, `*/*`, `text/*`, `application/json`, `image/avif,image/webp,*/*`, an empty `Accept`, `,;,=,`, or the two lines `application/json` and `*/*`
- **THEN** each answer is the plain 404 with `Cache-Control: no-store` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: An empty Accept line
- **WHEN** a request whose head reads `Accept:` with nothing after it, which `net/http` reads as the one line `""`, asks `/admin/nothing`
- **THEN** the answer is the plain 404 `404 page not found` with `Cache-Control: no-store` and the `Vary` of the request without the header (`ui` `TestErrorAnswerFollowsAccept`)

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

#### Scenario: A view navigation a guard refuses
- **WHEN** a request shaped as a view navigation asks a page its guard refuses with `ui.ErrorPage(404)`, a path under that guard that names nothing, and a path that names nothing anywhere, in a tree with an error page and in one without
- **THEN** the answers are equal byte for byte in each tree; a guard that refuses with `http.NotFound` writes its own plain text instead, as documented (`ui` `TestViewNavigationRefusedAnswersAsUnknown`)

#### Scenario: A view navigation to a page that ends itself
- **WHEN** a view navigation asks a page whose reads ran and that ends in `ui.NoPage` or `ui.Fail(404)`, and a path that names nothing
- **THEN** with an error page the answers are equal; without one they differ by `X-Templstack-Page` alone, which the page's answer carries: it says the path matches a page with a view, which the list of pages tells every visitor past the directory's guards (`ui` `TestViewNavigationNoPageAnswers`)

#### Scenario: A read's chain refuses
- **WHEN** the chain of a read refuses with `ui.ErrorPage` and with `http.NotFound`, in a page data request and in a view navigation, in both trees
- **THEN** the two answer alike, the build header included (`ui` `TestReadRefusalCarriesTheBuild`)

#### Scenario: HEAD with an empty Accept line
- **WHEN** a HEAD whose head reads `Accept:` with nothing after it asks a path that names nothing, through a real server
- **THEN** the answer has no body, `Vary: Accept`, `Cache-Control: no-store`, and the headers of a HEAD without `Accept` (`ui/uitest` `TestHeadEmptyAccept`)

#### Scenario: A render that ends past its deadline
- **WHEN** a path that names no page and a page that ends in `NoPage` are asked with a context whose deadline passed
- **THEN** each answer is 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)

#### Scenario: A view navigation to a page that ends in Fail
- **WHEN** a view navigation (a `POST` with the request, data, navigation and frame headers) with no `Accept`, with `*/*` and with `text/html` is made to `/hidden/fail` and `/hidden/forbid`, pages whose functions end in `Fail(404)` and `Fail(403)`, behind a directory whose error page writes `hidden error STATUS`, and the runtime's navigation in place (`GET`, `Accept: text/html`, `X-Templstack-Navigate: 1`) asks the same two pages
- **THEN** each view answer has the status of the failure (404, 403), the body of the navigation in place, which is the error page (`hidden error 404`, `hidden error 403`), `X-Templstack-Page` and no `X-Templstack-View`, and every header but `Cache-Control`, `Vary` and `X-Templstack-Page` equal to the navigation's; the view's `Cache-Control` is `no-store`, the navigation's `private, no-cache`; the document `GET` with `Accept: */*` answers the status as plain text with `Cache-Control: no-store` and no error page (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Fail(404) answers as a path that names no page
- **WHEN** a view navigation with `Accept: */*` is made to `/hidden/fail` and to `/hidden/nothing`, a path below it that names no page
- **THEN** the two answers have the same status and body (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Another method gets the plain answer
- **WHEN** `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` and `PROPFIND`, none shaped as a view navigation, ask `/admin/nothing` with `Accept: text/html`, and again without `Accept`
- **THEN** each answer is the plain 404 `404 page not found` with `Cache-Control: no-store`, and the two answers of a method are equal in status, body and every header but `Date` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A view navigation POST gets the page at a path that names no page
- **WHEN** a `POST` with `Content-Type: application/json` and the request, data, navigation and frame headers, with no `Accept` and with `Accept: */*`, asks `/admin/nothing`
- **THEN** each answer is 404 with `admin`'s error page, whatever its `Accept` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A GET with the headers of a view navigation
- **WHEN** a `GET` of `/admin/nothing` carries the headers of a view navigation, with `Accept: text/html` and without `Accept`
- **THEN** it is answered as a navigation in place: the first is 404 with `admin`'s error page, `Cache-Control: private, no-cache` and `Vary` of `Accept` and `X-Templstack-Navigate`, the second the plain 404 with `Cache-Control: no-store` and `Vary: Accept` (`ui` `TestGetWithViewNavigationHeadersFollowsAccept`)
