## MODIFIED Requirements

### Requirement: What a page announces is read from the runtime's script elements
`NavigateFrom`, `FollowFrom`, `ViewNavigate` and `PrefetchView` SHALL read
what the page on screen announces to the runtime only from the runtime's
script elements of the document, never from such a tag shown as text, in a
comment or in a template's content. The runtime's script elements of a page
SHALL be all script elements in the document, however written, whose `src`,
without query and fragment, is the URL of a runtime that a `type="module"`
element of the page loads; of several such URLs, the first whose elements
agree on a token SHALL count, else the first.

A page whose runtime script elements announce different tokens, or of which
one announces none or an empty one, SHALL have no token, as the runtime then
binds nothing: `Shard` SHALL find no placement on it.

#### Scenario: A sample of the runtime's tag
- **WHEN** a page on screen holds a copy of its script tag with another head digest inside `<xmp>`, `<textarea>`, `<noscript>`, a comment or a `<template>`, and a test navigates from it
- **THEN** the request carries the head digest of the page's own element (`ui/uitest` `TestShownOfSkipsWhatABrowserReadsAsText`; `internal/render` `TestRuntimeScripts`)

#### Scenario: Script elements that disagree
- **WHEN** a page holds a second script element of the same runtime URL, however written, with another token or none
- **THEN** `Shard` fails with `the answer holds 0`, saying that the elements announce different tokens or one of them none (`ui/uitest` `TestConflictingTokensBindNothing`; `internal/render` `TestPageTokenOfDisagreeingScripts`)

#### Scenario: Elements of another URL
- **WHEN** a page's runtime stands beside the plain runtime without a token or with another, or beside scripts of another host or file
- **THEN** the token is that of the runtime the page runs (`internal/render` `TestPageTokenOfDisagreeingScripts`, `TestRuntimeScripts`)

#### Scenario: A head digest planted
- **WHEN** a page on screen holds, besides its own, the plain runtime's element with a head digest, or a second element of its runtime's URL with one
- **THEN** the navigation sends its own digest in the first case and no `X-Templstack-Head` in the second (`ui/uitest` `TestShownOfReadsTheRuntimesOwnURL`)
