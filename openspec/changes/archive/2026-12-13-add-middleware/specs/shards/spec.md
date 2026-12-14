## ADDED Requirements

### Requirement: Shards behind middleware
A shard created by code of a package of a route tree SHALL be rendered again
behind the middleware chain of that package's directory, by the rules of
procedures, two chains included. A shard created outside every route tree
package SHALL be served without middleware. The request checks (404, 405,
415, 403) SHALL run before the middleware, the body only after it.

#### Scenario: Shard in a guarded directory
- **WHEN** `admin/stats.templ` places a shard created with `ui.NewShard0("admin.stats", Stats)` and a signed-out visitor sends a shard request for it
- **THEN** the middleware of `admin` answers and `Stats` does not run

#### Scenario: Forged shard request
- **WHEN** a request for `admin.stats` arrives without `X-Templstack-Request`
- **THEN** the response is 403 and the middleware does not run

### Requirement: Placing a guarded shard
A page or shard SHALL render a shard placed in it only when every middleware
of the shard's chain ran for the request being rendered, outermost first, as
the start of that request's chain. Otherwise the render SHALL fail as a
failing component does, with a logged message naming the shard and its
directory.

#### Scenario: Shard placed in a public shard
- **WHEN** a shard created outside every route tree package places `admin.stats` and a shard request renders it again
- **THEN** the shard request answers 500

#### Scenario: Shard placed below its directory
- **WHEN** `GET /admin/users` renders a page that places `admin.stats`
- **THEN** the shard renders

#### Scenario: Shard placed on a page outside its directory
- **WHEN** the root's page `/` places `admin.stats`
- **THEN** the page answers 500, the error page renders if there is one, and the log names `admin.stats` and `admin`

#### Scenario: Shard placed in a middleware's refusal
- **WHEN** the middleware of `admin` refuses a request by rendering a "not allowed" page in the admin layout, without handing the request on, and that layout places `admin.stats`
- **THEN** the render fails as on a page outside its directory: the chain counts as run only once its innermost middleware handed the request on

#### Scenario: Shard outside the tree
- **WHEN** a page anywhere places a shard created outside every route tree package
- **THEN** the shard renders

### Requirement: Values from middleware reach the shard
On a render again, the context of the shard's components and the request of
`ui.Request(ctx)` SHALL carry the values that the shard's middleware set on the
shard request. When a page places the shard, they SHALL carry the page
request's values.

#### Scenario: Signed-in user in a shard
- **WHEN** the middleware of `admin` hands on a request whose context holds the user `u` and `Stats` reads it from `ctx` while rendering again
- **THEN** `Stats` receives `u`

### Requirement: Redirects from middleware to a shard request
A redirect (a 3xx status with `Location`) that middleware answers to a shard
request SHALL become the shard redirect answer: 204 with
`X-Templstack-Redirect` holding the location, `Cache-Control: no-store`, no body
and no token. The destination rule SHALL apply; a refused destination SHALL
give a 500 without detail, logged. Another refusal SHALL be a failed shard
request, which keeps the current content.

#### Scenario: Session expired while a shard updates
- **WHEN** a signal of a page below `admin` changes after the session expired and the middleware answers the shard request with a 303 to `/signin`
- **THEN** the response is 204 with `X-Templstack-Redirect: /signin` and the sign-in page replaces the current entry

#### Scenario: Forbidden
- **WHEN** the middleware answers 403 to a shard request
- **THEN** the shard keeps its content and the failure is reported once in the console
