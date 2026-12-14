## MODIFIED Requirements

### Requirement: Server requests refuse redirects
Procedure and shard requests from the browser SHALL NOT follow an HTTP
redirect (status 3xx). Such a response SHALL count as a failed request. The
framework's 204 answer with `X-Templstack-Redirect` is not an HTTP redirect:
it is handled as "Redirected calls in the browser" (procedures) and "Shard
redirects" (shards) say.

#### Scenario: Redirected call
- **WHEN** the server answers a procedure request with a redirect
- **THEN** the redirect is not followed, the handler stops at the call and the failure is reported in the console

#### Scenario: Framework redirect answer
- **WHEN** the server answers a procedure request with 204 and `X-Templstack-Redirect: /account`
- **THEN** the browser goes to `/account` and reports no failure
