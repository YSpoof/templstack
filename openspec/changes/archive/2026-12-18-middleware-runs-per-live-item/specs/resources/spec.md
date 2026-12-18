## MODIFIED Requirements

### Requirement: How often a middleware runs
A middleware SHALL run once each time a request passes a chain it is in. One
HTTP request SHALL pass its own chain (the page's, the endpoint's, the
procedure's) once, and then, for a page data request, a view navigation and
a mutation whose answer carries resources, the chain of each distinct resource
it reads, so that a root middleware, which is in every chain, runs: once for a
page's `GET` or `HEAD`, whatever its render reads; once for a resource endpoint's request whatever the number of
its reads; once for the page plus once per resource in a page data request or a
view navigation; once for the procedure plus once per resource in a procedure's
answer that carries resources; once for the page plus once per resource in a
form's answer in place that carries resources; and, for a live connection and
for each update of its names, once per live shard, live resource and server
event it lists, each at its own endpoint path, with none of its own. Two reads of one
resource SHALL be one run, and two resources of one directory two. Every run
SHALL get the request as it arrived: its cookies unchanged, the method `POST`
and, for the run of an item, the path of its endpoint
(`/_templstack/resource/NAME`, `/_templstack/shard/NAME`, `/_templstack/event/NAME`); for the page's own chain, the page's path.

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

#### Scenario: A page's HEAD and a render that reads a resource
- **WHEN** a page whose render reads a resource is requested with `GET` and with `HEAD`
- **THEN** each is one run of the root middleware, at the page's path, and the render's read does not pass the chain again; the `HEAD` answers 200 with no body and the `Content-Type`, `Cache-Control` and page header of the `GET` (`ui` `TestMiddlewareRunsPageRenderReadsAResource`)

#### Scenario: A live connection with shards and events
- **WHEN** a live connection lists two live shards, a live resource and a server event
- **THEN** the root middleware runs once for each, at its own endpoint path (`/_templstack/shard/NAME`, `/_templstack/resource/NAME`, `/_templstack/event/NAME`), and not for the connection itself (`ui` `TestMiddlewareRunsLiveConnectShardAndEvent`)

#### Scenario: An update of a live connection's names
- **WHEN** a live connection that listed one live shard updates its names to two live shards, a live resource and a server event
- **THEN** the root middleware runs once for each, at its own endpoint path, and not for the update itself (`ui` `TestMiddlewareRunsLiveNamesUpdate`)
