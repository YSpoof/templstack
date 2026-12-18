## ADDED Requirements

### Requirement: A kept element stays with its visitor
The elements marked to be kept (`Keep()`) that a navigation in place pairs with
the destination's SHALL be paired only when the page left and the destination
were rendered for the same visitor (the visitor's tag each document carries).
When the destination is a page of another visitor's tag (a sign-out or a
sign-in shown in place), the destination's own element SHALL be shown and the
node rendered for the visitor before SHALL NOT be carried into it, as the
layouts' state and the snapshots are dropped there.

#### Scenario: Another visitor
- **WHEN** a page with a kept `<aside id="panel">` is navigated in place to two pages of the same visitor and then to a page of another visitor, each with its own panel
- **THEN** the panel is the same node after the first two, and the destination's own panel after the third (`browser` `navigate.keepVisitor.test.mjs`: `a kept element stays with its visitor: a page of another visitor shows its own`)

### Requirement: A change of URL state alone ends a navigation under way
A navigation that changes only URL state (a link, a form with `GET`, `ui.Go`, a
traversal), started while a navigation in place to another page still waits for
its answer, SHALL abort that navigation's request and end its marks, in the
History driver as the Navigation API driver does, so the page it would answer
with SHALL NOT replace the one the visitor chose to stay on and no pending mark
SHALL remain. Such a change SHALL cancel no prefetch: the links in view SHALL
stay armed and be fetched ahead.

#### Scenario: A page asked for, then a URL-state link
- **WHEN** a link to another page is clicked, its answer is delayed, a link that changes only the `page` parameter is clicked, and the first answer arrives
- **THEN** the first request is aborted, its page is not shown, the address is `/a?page=2`, the signal reads `2`, the page stays and no pending mark is left, in both drivers (`browser` `navigate.urlstate.test.mjs`: `history: ...` and `api: a change of URL state alone ends a navigation under way: its page, answered later, is not shown`)

#### Scenario: Links in view stay armed
- **WHEN** a link in a list marked to preload when visible is in view, a link that changes only URL state is clicked before the delay ends, and the delay ends
- **THEN** the link in view is fetched ahead (`navigate.urlstate.test.mjs`: `history: a change of URL state alone leaves the links in view armed: they are fetched ahead`)

### Requirement: A link with credentials in its address is the browser's
A link whose address holds a user or a password (`https://user@site/page`,
`https://user:secret@site/a?page=2`) SHALL be left to the browser: the runtime
SHALL NOT take its click over, also when only URL state would change, since
`history.pushState` refuses such an address, and it SHALL be loaded as a
document at once.

#### Scenario: A link with credentials
- **WHEN** a link to `https://user:secret@site.test/a?page=2` and one to `https://user@site.test/b` are clicked
- **THEN** the click is not cancelled, no request is made, and the address and the history are as they were (`browser` `navigate.urlstate.test.mjs`: `history: a link with credentials in its address is left to the browser, also one that would change only URL state`)

### Requirement: A link whose address is no URL is never fetched
A link whose address is no URL (`http://[`) SHALL be no link to fetch: the
prefetch SHALL skip it, and it SHALL stop neither the other links of a batch nor
the end of a navigation (the pending marks are cleared and a fallback document
load starts as for any destination).

#### Scenario: A malformed link beside others
- **WHEN** a list marked to preload when visible holds `<a href="http://[">` and two ordinary links, all in view, the events that arm a link fire for the bad one, and a link to a page that is no page of the runtime is clicked
- **THEN** the two ordinary links are fetched, nothing is fetched for the bad one, the destination loads as a document and the document has no pending mark (`browser` `prefetch.test.mjs`: `a link whose address is no URL is never fetched and breaks nothing: the others are, and a navigation still ends`)

### Requirement: A redirect the rule refuses is the server's navigation
A view navigation in a slash tree to the other form of a page's address SHALL
build the redirect in the browser only when the form rule of redirect
destinations accepts the destination. When it refuses (a backslash in the
query, more than 4096 bytes), the browser SHALL NOT build the redirect: it SHALL
go to the server, whose answer is an HTTP redirect, and the address SHALL load as
a document. The server's route handler SHALL answer a navigation in place with
the HTTP redirect, not the redirect answer (`204` with `X-Templstack-Redirect`),
when the destination is one the form rule refuses; for an accepted form it SHALL
answer the redirect answer to a navigation in place and the HTTP redirect to a
document load, and no redirect of the handler SHALL name another host.

#### Scenario: A refused destination in the browser
- **WHEN** a link to `/y?q=a\b` or to `/y?q=` followed by 5000 characters is clicked in a slash tree, the server answering a GET of `/y` with a redirect to `/y/` and the same query
- **THEN** only `GET /y` is sent and the address loads as a document (`browser` `navigate.viewSlashRefused.test.mjs`)

#### Scenario: An accepted destination in the browser
- **WHEN** a link to `/y?q=a` is clicked in the same tree
- **THEN** the redirect is built in the browser, one page data request `POST /y/` is sent, the render is the browser's and no document is loaded (`navigate.viewSlashRefused.test.mjs`)

#### Scenario: The server's answer
- **WHEN** `GET /posts/` is redirected to `/posts?q=a\b` or to a query of 5000 bytes, as a navigation in place
- **THEN** the answer is `308` with a `Location` and no `X-Templstack-Redirect`; to `/posts?q=a%5Cb` it is `204` with the header and no `Location`, and as a document load every form is `308` with a `Location` (`ui` `TestRouteRedirectOfARefusedFormIsAnHTTPRedirect`, `TestRouteRedirectOfAnAcceptedFormIsUnchanged`)

#### Scenario: Hostile addresses stay on this host
- **WHEN** a slash tree's handler is asked for `//evil.example/`, `/\evil.example/`, `/%2f%2fevil.example/`, `/pub?q=a\b`, a query of 5000 bytes or a query with a carriage return and line feed, as a navigation or a document
- **THEN** no destination names another host, and a query keeps the page's address with the slash (`ui/uitest` `TestSlashTreeRedirectStaysOnThisHost`)

### Requirement: An update of a reactive URL attribute is sanitised as a first render
A reactive URL attribute that the server writes through templ is sanitised by
the framework's rule and then by templ's (`templ.URL`): a value with a colon
before any slash and no scheme of templ's (`1http:x`, `:x`, `?q=a:b`, `#a:b`,
`12:30/details`, `java script:x`), or with leading spaces, SHALL be
`about:invalid#TemplFailedSanitizationURL`; `/a?q=a:b` and `HTTPS://x` SHALL stay;
`ftp://host/file` and `javascript:x` SHALL be `#`. An update of the binding in
the browser SHALL write what a first render writes, and what a block's render
(`b.attr`, `b.attrValue`) writes, for every value, for `href`, `src`,
`data-src`, `xlink:href`, `xmlns:x` and `iconurl`; `ping`, which only the
framework's rule treats as a URL, keeps its value. An attribute's name SHALL be
lowered as the server does (`strings.ToLower`: `İcon` is `icon` to it), the
block's render and the update agreeing; templ lowers ASCII letters only, so a
name that is a URL attribute by Go's rule alone (`İcon`, `bacKground` with a Kelvin
sign) gets the framework's rule (`javascript:x` is `#`) and not templ's (`1http:x`
is kept).

#### Scenario: Values and names
- **WHEN** a signal bound to `href`, `SrC`, `data-src`, `xlink:href`, `xmlns:x` or `iconurl` is set to each value above
- **THEN** the attribute holds what the table above says, and for `ping` it holds `1http:x` (`browser` `runtime.attribute.test.mjs`: `an update of a URL attribute is sanitized as templ sanitizes the server's`)

#### Scenario: Equal to a block's render
- **WHEN** the signal of an `href` is set to `1http:x`, `?q=a:b`, `/x`, `mailto:a@b`, `javascript:x`, `ftp://h`, `a b:c` and `""`
- **THEN** `b.attrValue("href", true, value)` writes the attribute the update wrote (`runtime.attribute.test.mjs`: `a block's render and an update write a URL attribute alike`)

#### Scenario: A name lowered by Go's rule
- **WHEN** a signal bound to `İcon`, `cİte`, `data-actİon` or `x:profİle` is set to `javascript:x`, then to `1http:x`
- **THEN** the first writes `#` in the update and in the block's render, and the second is left as it is; `bacKground` with a Kelvin sign keeps `1http:x` and gets `#` for `javascript:x` (`runtime.attribute.test.mjs`: `an update of a URL attribute is sanitized as templ sanitizes the server's`, `the URL rule lowers an attribute's name as the server does`)
