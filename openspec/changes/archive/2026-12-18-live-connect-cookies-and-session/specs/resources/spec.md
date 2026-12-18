## MODIFIED Requirements

### Requirement: What a later run of a request's middleware sees
The runs of one HTTP request SHALL share its record: a cookie an earlier run set
with `ui.SetCookie` SHALL be what `ui.Cookie` reads in a later run, and a session
it started SHALL be what `ui.Session` gives, while `r.Cookie` SHALL stay the
request's own cookies as they arrived. A live connection is one HTTP request
too: the runs of its checks SHALL share its record, and the cookies they set
SHALL go out with its answer (`live-shards`). What the page's chain puts in the
request's context SHALL reach a resource's function inline in the page's render
only, and no endpoint, page data request, view navigation or answer that carries
resources SHALL see it.

#### Scenario: Cookies and session across runs
- **WHEN** the first run of a request's middleware sets `seen` and starts a session, and the page data request, the procedure's answer or the form's answer in place then runs the resources' chains
- **THEN** each later run is on the same record, `ui.Cookie` reads `seen`, `r.Cookie` has no such cookie and `ui.Session` is the session started (`ui` `TestMiddlewareRunsShareTheRecord`: `page data`, `procedure with a riding resource`, `form post with a riding resource`)

#### Scenario: A live connection
- **WHEN** a live connection lists two live resources behind that middleware
- **THEN** the second run is on the same record as the first, `ui.Cookie` reads `seen`, `r.Cookie` has no such cookie and `ui.Session` is the session started (`ui` `TestMiddlewareRunsShareTheRecord`, the live connection at its end; with two live shards `TestLiveConnectSharesTheRecord`)

#### Scenario: The page chain's context value
- **WHEN** the page's directory chain stores a value in the context and a resource's function reads it, on each path
- **THEN** only the inline read in the render sees it (`ui` `TestPageChainValueOnlyInline`)
