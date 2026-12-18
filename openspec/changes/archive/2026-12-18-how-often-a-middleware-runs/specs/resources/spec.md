## ADDED Requirements

### Requirement: How often a middleware runs
A middleware SHALL run once each time a request passes a chain it is in. One
HTTP request SHALL pass its own chain (the page's, the endpoint's, the
procedure's) once, and then, for a page data request, a view navigation and
a mutation whose answer carries resources, the chain of each distinct resource
it reads, so that a root middleware, which is in every chain, runs: once for a
page's `GET`; once for a resource endpoint's request whatever the number of
its reads; once for the page plus once per resource in a page data request or a
view navigation; once for the procedure plus once per resource in a procedure's
answer that carries resources; once for the page plus once per resource in a
form's answer in place that carries resources; and, for a live connection,
once per live resource it lists, with none of its own. Two reads of one
resource SHALL be one run, and two resources of one directory two. Every run
SHALL get the request as it arrived: its cookies unchanged, the method `POST`
and, for a resource's run, the path of the resource's endpoint
(`/_templstack/resource/NAME`); for the page's own chain, the page's path.

#### Scenario: A page and its endpoints
- **WHEN** a root middleware counts its runs for a page's `GET`, and for a request of the resource endpoint with one set
- **THEN** each runs it once, the first with the page's path and the second with `POST /_templstack/resource/NAME` (`ui` `TestMiddlewareRunsPerRequest`: `page GET`, `resource endpoint`)

#### Scenario: A page data request and a view navigation
- **WHEN** a page data request reads one resource, two resources of one directory, resources of two directories, or two sets of one resource, and when a view navigation reads one
- **THEN** the middleware runs once for the page and once per resource named, in the order the reads name them (`ui` `TestMiddlewareRunsPerRequest`: `page data, one read`, `page data, two reads of one resource`, `page data, two resources of one directory`, `page data, resources of two directories`, `view navigation`)

#### Scenario: A mutation's answer that carries resources
- **WHEN** a procedure's answer, and a form's answer in place, each carry one resource
- **THEN** the middleware runs once for the procedure or the page and once for the resource (`ui` `TestMiddlewareRunsPerRequest`: `procedure with a riding resource`, `form post with a riding resource`)

#### Scenario: A live connection
- **WHEN** a live connection lists two live resources of two directories
- **THEN** the root middleware runs twice, at each resource's endpoint path, and not for the connection itself (`ui` `TestMiddlewareRunsPerRequest`)

### Requirement: What a later run of a request's middleware sees
The runs of one HTTP request SHALL share its record: a cookie an earlier run set
with `ui.SetCookie` SHALL be what `ui.Cookie` reads in a later run, and a session
it started SHALL be what `ui.Session` gives, while `r.Cookie` SHALL stay the
request's own cookies as they arrived. At a live connection what each run sets
SHALL be dropped before the next. What the page's chain puts in the request's
context SHALL reach a resource's function inline in the page's render only,
and no endpoint, page data request, view navigation or answer that carries
resources SHALL see it.

#### Scenario: Cookies and session across runs
- **WHEN** the first run of a request's middleware sets `seen` and starts a session, and the page data request, the procedure's answer or the form's answer in place then runs the resources' chains
- **THEN** each later run is on the same record, `ui.Cookie` reads `seen`, `r.Cookie` has no such cookie and `ui.Session` is the session started (`ui` `TestMiddlewareRunsShareTheRecord`: `page data`, `procedure with a riding resource`, `form post with a riding resource`)

#### Scenario: A live connection
- **WHEN** a live connection lists two live resources behind that middleware
- **THEN** both runs find no cookie `seen`, as the first run (`ui` `TestMiddlewareRunsShareTheRecord`)

#### Scenario: The page chain's context value
- **WHEN** the page's directory chain stores a value in the context and a resource's function reads it, on each path
- **THEN** only the inline read in the render sees it (`ui` `TestPageChainValueOnlyInline`)

### Requirement: A wrapper around the handler reaches every read
A wrapper an application puts around `Handler()` (a value in the context, a
deadline, a cancel at the end of the request) SHALL reach every function the
framework runs for a request: a resource's function, from `cx` and from
`cx.Request()`, on the endpoint, in a page data request, in a view navigation,
inline in a render and in the answers of a procedure and a form that carry
resources; and the audience function of a live resource, on the paths that ask
it and when a connection lists it, whose open frame is then followed by no
stale frame. The wrapper's deadline SHALL be the deadline of every read's
context and of the audience function's, and the context SHALL end with the
request. A read that waits on its context SHALL return when the client's
context is cancelled and when the deadline passed: for a cancelled client the
endpoint, a page data request and a view navigation SHALL answer nothing, an
inline read SHALL fail the render with 500, and a rider SHALL not run, its
mutation's answer standing; for a deadline that passed they SHALL answer 503,
500 inline and as for a cancelled client for a rider. Neither SHALL be told to the error hook.

#### Scenario: The wrapper's value
- **WHEN** a wrapper puts a value in the context, and a resource is read on each path
- **THEN** the function sees it from `cx` and `cx.Request()`, and the audience function sees it on the paths that carry its generation (`ui` `TestWrapperValueReachesEveryRead`)

#### Scenario: At a live connect
- **WHEN** a connection lists a live resource behind the wrapper
- **THEN** the audience function sees the wrapper's value and deadline, the open frame names the audience's generation and nothing follows it (`ui` `TestWrapperValueAtLiveConnect`)

#### Scenario: The deadline and the end of the request
- **WHEN** a wrapper sets a deadline and cancels when the request ends
- **THEN** each read's context has that deadline and is cancelled afterwards, on each path (`ui` `TestWrapperDeadlineAndCancel`)

#### Scenario: A cancelled client and a passed deadline
- **WHEN** a read waits on its context while the client's context is cancelled, and while the wrapper's deadline passed
- **THEN** the function returns with its context done, and the answers are those above, nothing told to the error hook (`ui` `TestWrapperCancelledParent`, `TestWrapperDeadlinePassed`)
