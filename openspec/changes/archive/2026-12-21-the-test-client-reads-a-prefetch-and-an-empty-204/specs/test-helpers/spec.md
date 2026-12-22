## ADDED Requirements

### Requirement: Prefetching a view navigation
`c.PrefetchView(from, path, uitest.Read(res, args...)...)` SHALL send the view
navigation of `path` from the page `from` on screen as `ViewNavigate` sends it,
plus the header `X-Templstack-Prefetch: 1`, as the runtime sends it ahead of
the click, and every other header SHALL be `ViewNavigate`'s. Its answer SHALL
be what `ViewNavigate`'s is: the frame document, `a.Viewed()` true, with
`a.Item(i)` for the reads. A prefetch SHALL consume nothing, no flash and no
one-time value. A page that would show a flash SHALL not be fetched ahead: the
answer SHALL be `204` with `Cache-Control: no-store`, no redirect, no body and
no build in `X-Templstack-Page`, which `a.NotFetchedAhead()` SHALL report;
`LoadsDocument()`, `Redirect()` and `Viewed()` SHALL be false for it. The
runtime drops it and the click's request, `ViewNavigate`, gets the page with
the flash, which the prefetch left. `a.NotFetchedAhead()` SHALL be true for a
`204` that carries no build, no redirect and no body only, false for the short
answer that carries the build, a redirect answer, a whole page and a `204`
with a body. A `from` that is nil, or a path that is no path, SHALL fail the
test, naming `uitest.PrefetchView`. The request SHALL be sent whether or not
the runtime would prefetch, as for `ViewNavigate`.

#### Scenario: The prefetch of a view navigation
- **WHEN** a test prefetches `/data` from the page `/data` with `Read(data.Posts, 1)`, and then sends the view navigation of the same
- **THEN** the prefetch is a `POST` of `/data` with the one header `X-Templstack-Prefetch: 1`, which the navigation lacks, every other header is equal, and the answer is `Viewed()` with the status, the `Clean()` page and the item 0 of the navigation's (`ui/uitest` `TestPrefetchView`)

#### Scenario: Nil and no path
- **WHEN** `PrefetchView` is called with a nil `from`, or with the path `data`
- **THEN** the test fails naming `uitest.PrefetchView` and `nil`, or `not a path` (`TestPrefetchView`)

#### Scenario: A page that would show a flash
- **WHEN** a client with a flash cookie `success:Saved` prefetches `/data` from `/data`, and then sends the view navigation
- **THEN** the prefetch's answer is `204` with `NotFetchedAhead()` true, `LoadsDocument()`, `Redirect()` and `Viewed()` false, no body, `Cache-Control: no-store` and no `X-Templstack-Page`, the flash cookie is still set, and the navigation's answer is `200` whole with `NotFetchedAhead()` and `Viewed()` false (`TestPrefetchViewNotFetchedAhead`)

#### Scenario: What NotFetchedAhead reads
- **WHEN** `NotFetchedAhead()` reads a `204` without headers, a `204` with the build, a `204` with a redirect, a `200` and a `204` with a body
- **THEN** it is true for the first only (`TestNotFetchedAhead`)

#### Scenario: The exported names
- **WHEN** the exported names of package `uitest` are listed
- **THEN** they hold `Client.PrefetchView func(from *Answer, path string, reads ...PageRead) *Answer` and `Answer.NotFetchedAhead func() bool` (`TestExportedNames`)

## MODIFIED Requirements

### Requirement: Navigating in place from a page on screen
`c.NavigateFrom(from, path)` SHALL send the runtime's navigation in place of
`path` from the page `from` (an answer on screen): `Navigate`'s request plus
`X-Templstack-Head` with the head digest read from `from`'s body as the
runtime reads it (the one script element that carries `data-templstack-head`),
and no such header when the page carries none (a `csr=false` page). A `from`
that is nil, or a path that is no path, SHALL fail the test. A destination of
another head than `from`'s SHALL answer the short answer: `204`, the build in
`X-Templstack-Page`, `Cache-Control: no-store`, no redirect and no body, on
which the runtime loads the address as a document. `a.LoadsDocument()` SHALL
report it: true for a `204` that carries the page's build, no redirect and an
empty body only, false for a redirect answer, a `204` of no page (the
prefetch's "not fetched ahead", which `a.NotFetchedAhead()` reads, requirement
"Prefetching a view navigation"), a `204` with a body, a whole page and a frame
document. A body in the short answer is page content leaked: a real connection
drops a `204`'s body but the test client's recorder keeps it, so such an answer
SHALL NOT load as a document, and the leak shows. For the short answer `Redirect()` SHALL be `""` and `Viewed()` false,
and it SHALL have consumed nothing: a flash set before it is shown by the
`Get` that follows. A redirecting destination SHALL still answer its redirect.

#### Scenario: The same head
- **WHEN** a test navigates from `/signin` to `/welcome`, a page of the same head
- **THEN** the answer is `200` with the page whole, `LoadsDocument()`, `Viewed()` and `Redirect()` are false, and the request is a `GET` with `X-Templstack-Navigate: 1` and one `X-Templstack-Head` equal to the digest of `/signin` (`ui/uitest` `TestNavigateFromSameHead`)

#### Scenario: Another head
- **WHEN** a client with a flash cookie navigates from `/signin` to `/data`, a page of another head
- **THEN** the answer is `204` with `LoadsDocument()` true, `Redirect()` empty, `Viewed()` false, no body, `X-Templstack-Page` and `Cache-Control: no-store`, the flash cookie is still set, and `Get("/data")` answers the page (`TestNavigateFromOtherHead`)

#### Scenario: A redirect, and Navigate
- **WHEN** a view navigation from a page naming another head goes to a page that redirects, and then `Navigate("/welcome")` is sent with a flash waiting
- **THEN** the first answer is `204` with `Redirect()` equal to `/signin`, `LoadsDocument()` and `Viewed()` false; the second is `200` whole, not `LoadsDocument()`, and carries no `X-Templstack-Head` (`TestNavigateFromRedirectAndNavigate`)

#### Scenario: No head on screen, nil and no path
- **WHEN** the page on screen carries no head digest, and `NavigateFrom` is called with a nil `from` or with `welcome`
- **THEN** the page comes whole and no `X-Templstack-Head` is sent; the two calls fail the test naming `uitest.NavigateFrom` and `nil` and `not a path` (`TestNavigateFromNoHead`)

#### Scenario: What LoadsDocument reads
- **WHEN** `LoadsDocument()` reads a `204` with the build, one with the build and a redirect, a `204` without a build, a `200` with the build, a `204` with the build and a body, and a `200` with the build and `X-Templstack-View: 1`
- **THEN** it is true for the first only (`TestLoadsDocument`)

#### Scenario: A body leaked into the short answer
- **WHEN** a handler writes `<main>secret</main>` after a `204` that carries `X-Templstack-Page`, which the recorder keeps, and a test gets it
- **THEN** the answer's `Body` holds the page, `LoadsDocument()` is false for it, and true once the body is emptied (`TestLoadsDocumentNeedsEmptyBody`)
