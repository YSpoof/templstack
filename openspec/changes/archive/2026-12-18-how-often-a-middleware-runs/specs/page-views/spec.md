## ADDED Requirements

### Requirement: A redirect or a chosen status answers a view navigation
A redirect of the page's directory chain (an HTTP redirect of 302, 303, 307 or
308) SHALL answer a view navigation as it answers the page's `GET` navigation:
204, the destination in `X-Templstack-Redirect`, the build in
`X-Templstack-Page`, `Cache-Control: no-store`, no body and no `Location`,
with nothing behind the chain run, and a page data request alone SHALL get the
same answer without the page header. A destination with a query SHALL go whole,
a relative one as `http.Redirect` resolves it against the page's path, and
one the redirect rule refuses (another site, a scheme-relative address, a
backslash in the path or the query) SHALL be a 500 equal to the `GET`
navigation's, logged and told to the error hook with that navigation's, with no
redirect header and no `Location`. A read whose function calls `cx.Redirect(to)`
SHALL end the request alike in a view navigation and a page data request: the
same redirect answer, the reads after it not run, none of the reads' results
sent, and a destination refused as a chain's is. A read whose function calls
`cx.Fail(403)` or `cx.Fail(410)` SHALL be no redirect: the page data request
answers 200 with the item `[STATUS]`, a view navigation the `GET`
navigation's answer with that status, the reads around it all run.

#### Scenario: A chain redirects
- **WHEN** the page's chain answers `http.Redirect` with each of the four statuses to `/login`, `/login?next=%2Fposts%2F3` and `login`
- **THEN** a view navigation gets 204 with `X-Templstack-Redirect` `/login`, `/login?next=%2Fposts%2F3` and `/posts/login`, the build in `X-Templstack-Page`, `no-store`, `Vary` naming the navigate header, no body; a page data request the same without the page header; no page function and no read ran (`ui` `TestViewNavigationChainRedirectAnswers`)

#### Scenario: A destination the rule refuses
- **WHEN** the chain redirects to `https://evil.example/x`, `//evil.example/x`, `/login?next=a\b` or `/a\b`
- **THEN** the view navigation is the `GET` navigation's 500, both logged `ui: redirect destination refused` and told, nothing ran behind the chain (`ui` `TestViewNavigationChainRedirectRefused`)

#### Scenario: A resource redirects
- **WHEN** a batch reads `a`, one that calls `cx.Redirect("/signin")` and `b`
- **THEN** a view navigation and a page data request answer 204 with `X-Templstack-Redirect` `/signin`, the page header, no `Location`, `no-store` and no body, and two reads ran (`ui` `TestViewNavigationResourceRedirect`)

#### Scenario: A resource redirects off the site
- **WHEN** a read calls `cx.Redirect("https://evil.example/x")`
- **THEN** both paths answer 500 without a redirect header or `Location`, and each is logged and told (`ui` `TestViewNavigationResourceRedirectRefused`)

#### Scenario: A resource chooses a status
- **WHEN** a read among others calls `cx.Fail(403)` or `cx.Fail(410)`
- **THEN** the page data request is 200 with `[["t","a"],[STATUS],["t","b"]]`, and the view navigation equals the `GET` navigation's page with that status, byte for byte but the render's token (`ui` `TestViewNavigationResourceFail`)
