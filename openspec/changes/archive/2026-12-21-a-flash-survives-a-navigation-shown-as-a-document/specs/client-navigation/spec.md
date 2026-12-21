## ADDED Requirements

### Requirement: A navigation names the head on screen
Every page request of a navigation in place, a fetch ahead included, SHALL carry `X-Templstack-Head` with the head digest of the page on screen
(`data-templstack-head`), beside `X-Templstack-Navigate: 1`, and none when the
page on screen has no digest.

#### Scenario: The header of a link and of a prefetch
- **WHEN** a link is followed in place and another is fetched ahead, from a page whose head digest is `head1`
- **THEN** the prefetch's headers are `X-Templstack-Navigate: 1`, `X-Templstack-Prefetch: 1` and `X-Templstack-Head: head1`, and the click's are `X-Templstack-Navigate: 1` and `X-Templstack-Head: head1` (`browser/test/prefetch.test.mjs`: `a prefetch carries X-Templstack-Prefetch besides X-Templstack-Navigate and the head on screen`)

#### Scenario: The fetch of a link
- **WHEN** a link is followed under either driver
- **THEN** the first request carries `X-Templstack-Head: head1` (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose page loads as a document ...` and `api: ...`)

### Requirement: The server's short answer loads the address as a document
An answer of `204 No Content` to a navigation in place with this build in
`X-Templstack-Page` and no `X-Templstack-Redirect`, to a request that is no
prefetch, SHALL be read as "this destination loads as a document": the runtime
SHALL load the address as a document, as it does for a page of another head,
under both drivers, for a link's address, for the destination a link's
redirect met and for the destination of a procedure's redirect. When a
redirect's destination loads as a document the runtime SHALL load the
destination, not the address that redirected. A 204 without
`X-Templstack-Page` or with another build SHALL load the address as a
document as before. A prefetch given a 204 without a redirect SHALL drop it as
declined ("A page with a flash waiting is not fetched ahead", capability
`flash-messages`).

#### Scenario: A link to a page the server answers short
- **WHEN** a link to `/x`, answered 204 with this build and no redirect, and a link to a page of another head are followed, under each driver
- **THEN** each loads its own address as a document (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose page loads as a document loads it, as a page of another head; the fetch names the head on screen` and `api: ...`)

#### Scenario: A 204 without the build or of another build
- **WHEN** a link is answered 204 without `X-Templstack-Page`, or with another build in it
- **THEN** the address loads as a document after one request, under each driver (`browser/test/navigate.documentAnswer.test.mjs`: `history: a 204 without the build, or of another build, to a click loads the address as a document, as before` and `api: ...`)

#### Scenario: A redirect to a page that loads as a document
- **WHEN** a link to `/r` is answered by a redirect to `/x`, which the server answers short, and another to a page of another head
- **THEN** the destination loads as a document, `/x` and not `/r`, after the requests `/r` and `/x` (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose redirect meets a page that loads as a document loads that page, not the link` and `api: ...`)

#### Scenario: A procedure's redirect
- **WHEN** a procedure's answer redirects to `/x`, which the server answers short, and another procedure's to a page of another head
- **THEN** each loads its destination as a document, the same way (`browser/test/navigate.documentAnswer.test.mjs`: `history: a procedure's redirect to a page that loads as a document loads it, as one to a page of another head` and `api: ...`)
