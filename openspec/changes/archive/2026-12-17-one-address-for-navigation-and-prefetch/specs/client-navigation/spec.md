# Spec Delta

## ADDED Requirements

### Requirement: A prefetch asks for the address its click asks for
Once `pages.js` names the tree's pages, a link SHALL be fetched ahead, and its answer kept, at the address the server answers without a redirect: the form of its page's address that a view navigation asks for (a slash tree's path with its final slash, any other tree's path without it), also for a page without a view. The click SHALL ask for the same address and take that answer: a link and its click SHALL cost one request, never a redirect and then the page. An answer that is itself a redirect, which the server gives, SHALL be kept and followed by the click as before.

#### Scenario: A link without the slash in a slash tree
- **WHEN** a link to `/y`, whose route has a view, is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `GET /y/` is sent, on the hover, and the click takes its answer: the server's page, at `/y/`

#### Scenario: A route without a view
- **WHEN** a link to `/a/b` of a slash tree, whose route has no view, is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `GET /a/b/` is sent, and the click takes its answer: the server's page, at `/a/b/`

#### Scenario: Outside a slash tree
- **WHEN** a link to `/x/` in a tree whose addresses end without a slash is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `GET /x` is sent, and the click takes its answer, at `/x`

#### Scenario: A redirect of the server
- **WHEN** a link to `/z/` is marked `hover`, the pointer rests on it, and the server answers `GET /z/` with a redirect to `/x/`, and the visitor clicks
- **THEN** the click takes that answer and follows it as a view navigation: `GET /z/` and `POST /x/`, rendered by the browser at `/x/`

#### Scenario: A link already at its address
- **WHEN** a link to `/x/` of a slash tree is marked `hover` and fetched
- **THEN** the request is `GET /x/`

#### Scenario: A page the browser cannot tell the address of
- **WHEN** a press fetches a link to a file-like page (`/feed.xml`) of a slash tree, and the visitor clicks
- **THEN** the link is fetched as written, and the click takes that answer
