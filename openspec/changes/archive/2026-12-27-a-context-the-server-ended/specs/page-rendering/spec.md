## ADDED Requirements

### Requirement: A page render that fails with its context ended
A page render that fails while the request's context is done, whatever the
failure, SHALL try no error page. With the client still there (a deadline
passed, or a middleware of the chain cancelled the context it handed on) the
answer SHALL be 503 `503 service unavailable`, written through the
framework's writer, so that it carries the cookies an answer with a 5xx
status carries: those a kept function of `ui.OncePerRequest` set and a
deletion of the session's cookie (`sessions`, "Failed answers carry no
cookies"). It SHALL carry `Cache-Control: no-store`, whatever the chain set.
For a middleware's cancel one `WARN` SHALL be logged per answer, as
`ui: a middleware handed on a context it cancelled: answered 503` with the
request's path; a deadline SHALL not be warned. Neither ended context SHALL
be told to the error hook. What a chain writes after that 503 SHALL NOT
change its status; its text follows the body. When the client went away
nothing SHALL be written. The client SHALL count as gone when the context its
request arrived with at the framework's outermost handler was cancelled, not
only one a middleware derived from it; a handler around the framework's that
cancels its own context counts as the client, and so does a context of
`http.Server.BaseContext` that the application cancels at a shutdown.

#### Scenario: A chain that ends the context it hands on
- **WHEN** a page's middleware sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and a read inline in the page fails the render
- **THEN** the answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and the cancel is warned once with the path, the deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/inline_render`, `deadline/inline_render`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the page's middleware cancels its own too
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`: `inline_render`)

#### Scenario: A chain that writes after the 503
- **WHEN** a page's middleware cancels the context it hands on and writes a 504 of its own after `next`, with no buffer between, and the page's read fails the render
- **THEN** the status stays 503, the chain's text follows the body and the page rendered once (`ui` `TestChainAnswersAfterItsCancel`)
