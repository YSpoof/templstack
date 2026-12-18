## ADDED Requirements

### Requirement: A middleware names the request it serves
`ui.IsDataRequest(r)` SHALL be true for a page data request, a `POST` to a
page's URL with `X-Templstack-Data: 1`, and `ui.IsViewNavigation(r)` for such a
request that is a view navigation, with `X-Templstack-Navigate: 1` and the
frame digest of the page on screen, to a page whose view the browser renders.
Both SHALL be false for a document load, a `GET` navigation, a form submission
and a procedure call, and `IsViewNavigation` false for a page data request
that carries no frame digest. In the chain of a resource run for one of its
reads both SHALL be false: that request is the endpoint's. They read headers,
which any client can send, so they SHALL NOT decide access.

#### Scenario: Each kind of request
- **WHEN** a middleware of the page's chain and one of a resource's record what the two functions say for a document load, a `GET` navigation, a page data request, a view navigation and a page data request with `X-Templstack-Navigate` and no frame
- **THEN** the page's chain sees neither, neither, the first only, both, and the first only; the resource's chain sees neither in each (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: A form submission and a procedure call
- **WHEN** a form submission with `X-Templstack-Navigate: 1` and a procedure call are asked
- **THEN** neither is a data request or a view navigation (`ui` `TestIsDataRequestAndViewNavigation`)

### Requirement: A middleware has a view navigation answered with the page
`ui.AnswerWithPage(ctx)`, called by a middleware of a page's chain with the
request's context before it hands the request on, SHALL have the view
navigation it serves answered with the whole page: the bytes of the page's
`GET` navigation answer, with the headers and status the answer has when no
frame is on screen, so that no read runs behind its resource's chain, the
page function and each read run once, and the page's render reads with the
context the page's chain handed on. On any other request it SHALL do nothing:
a `GET` navigation, a page data request without navigation, a resource's
endpoint, and a call from a resource's chain, which runs once the page's chain
ran, SHALL be answered as without it.

#### Scenario: The whole page
- **WHEN** a page chain's middleware that stores a viewer `rotated` in the context calls `AnswerWithPage` for a view navigation whose resource's chain stores `arrived`
- **THEN** the answer equals the `GET` navigation's, shows `rotated`, carries the build header and the fallback's `Content-Type` and `Cache-Control`, and the page function and the read run once each; without the call the answer is the frame document with `arrived` and no `rotated` (`ui` `TestAnswerWithPage`)

#### Scenario: Any other request
- **WHEN** the same middleware calls it on a `GET` navigation, a page data request, the resource's endpoint, and (as a resource's chain's middleware) on a view navigation
- **THEN** the first shows `rotated` as always, the page data request and the endpoint answer as without the call, and the view navigation is answered with its frame document (`ui` `TestAnswerWithPageElsewhere`)
