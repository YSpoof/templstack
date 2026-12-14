# Spec Delta

## MODIFIED Requirements

### Requirement: Shards behind middleware
A shard created by code of a package of a route tree, or of a package attached
to a directory, SHALL be rendered again behind the middleware chain of that
directory, by the rules of procedures, two chains included. A shard created
outside those packages SHALL have no middleware; where it is served at all is
`tree-isolation`'s. The request checks (404, 405, 415, 403) SHALL run before
the middleware, the body only after it.

#### Scenario: Shard in a guarded directory
- **WHEN** `admin/stats.templ` places a shard created with `ui.NewShard0("admin.stats", Stats)` and a signed-out visitor sends a shard request for it
- **THEN** the middleware of `admin` answers and `Stats` does not run

#### Scenario: Forged shard request
- **WHEN** a request for `admin.stats` arrives without `X-Templstack-Request`
- **THEN** the response is 403 and the middleware does not run

#### Scenario: Shard of an attached package
- **WHEN** `admin` attaches `features/ban`, which declares shard `ban.list`, and the root's page `/` places it
- **THEN** the page answers 500, as for a shard of `admin` placed outside its directory

### Requirement: Placing a guarded shard
A page or shard SHALL render a shard placed in it only when every middleware
of the shard's chain ran for the request being rendered, outermost first, as
the start of that request's chain. Otherwise the render SHALL fail as a
failing component does, with a logged message naming the shard and its
directory.

#### Scenario: Shard placed in a public shard
- **WHEN** a shard of the tree in a directory without middleware places `admin.stats` and a shard request renders it again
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
- **WHEN** a page of a program without route trees places a shard of no tree
- **THEN** the shard renders; on a tree's handler the render fails (`tree-isolation`)
