## ADDED Requirements

### Requirement: A stream whose context ended before its first frame
A direct stream whose request's context is done before its first frame SHALL,
once its function returned or outlived the grace, answer 503
`503 service unavailable` through the framework's writer, with the cookies a 5xx answer carries and `Cache-Control: no-store`, while the client is there (a deadline passed, or a
middleware of the chain cancelled the context it handed on), and SHALL write
nothing when the client went away: the context the request arrived with at
the framework's outermost handler was cancelled, also by a handler around it
that cancels its own, or `http.Server.BaseContext`'s by the application.
A middleware's cancel SHALL be warned and neither ended context told to the
error hook, as for a page (`page-rendering`, "A page render that fails with
its context ended"). This SHALL stand in place of a redirect, a status
chosen with `cx.Fail` and an error the function returned; a panic is still a
500. The stream's own limits do not end the request's context.

#### Scenario: A chain that ends the context it hands on
- **WHEN** a stream's middleware sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and the stream sends nothing
- **THEN** the answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and the cancel is warned once with the path, the deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/stream`, `deadline/stream`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the stream's middleware cancels its own too
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`: `stream`)

## MODIFIED Requirements

### Requirement: Redirects and panics in a stream
Before the first frame a stream SHALL answer a panic as a call does (500),
and, while the request's context is not done, a redirect as a call does
(204 with `X-Templstack-Redirect`). After the first frame a
redirect SHALL be refused and logged, and a panic logged; both SHALL end the
stream with `["fail"]`. `cx.Emit` in a stream SHALL end it as failed, logged.

#### Scenario: Redirect before a value
- **WHEN** a stream calls `cx.Redirect("/login")` and returns before sending
- **THEN** the answer is 204 with `X-Templstack-Redirect: /login`

#### Scenario: Redirect after a value
- **WHEN** a stream sends a value and then calls `cx.Redirect("/login")` and returns
- **THEN** the body ends with `["fail"]` and the log names the refused redirect
