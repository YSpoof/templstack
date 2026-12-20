## MODIFIED Requirements

### Requirement: The other form of a page address
The handler SHALL answer the other form of a page's address, for every
method, with a 308 redirect to the tree's form, keeping the query: in a
default tree a path ending in `/` (not the root) whose form without the slash
is a page; in a slash tree a path without the final `/` that is a page that
is not file-like. The root `/` and unknown paths SHALL NOT be redirected.
The redirect SHALL come behind the page's own middleware.

#### Scenario: Slash tree, page without the slash
- **WHEN** a slash tree has the page `/about` and `GET /about?x=1` is requested
- **THEN** the response is a 308 redirect to `/about/?x=1`

#### Scenario: Every method
- **WHEN** `HEAD /about`, `POST /about?_form=signup` or `PUT /about` is sent to a slash tree
- **THEN** each answer is a 308 redirect to `/about/` with the query kept

#### Scenario: Unknown path
- **WHEN** `GET /nothing/` or `GET /nothing` is requested in either form of tree
- **THEN** the error page answers 404 without a redirect

#### Scenario: Root
- **WHEN** `GET /` is requested of a slash tree
- **THEN** the root page renders without a redirect

#### Scenario: Under a guard
- **WHEN** the guard of `admin` answers a visitor with `ui.ErrorPage(w, r, 404)` and that visitor asks `/admin` of a slash tree whose page is `/admin/`
- **THEN** the answer is the one of `/admin/nothing`, not the 308; a visitor the guard admits gets the 308 (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: The other form behind the chain of every page
- **WHEN** a slash tree has the guarded page `/members/`, its sign-in page `/members/login/` (which the guard exempts by the address as sent, the slash form only), and the unguarded pages `/pub/`, `/items/7/` and `/files/a/b/`, and an anonymous visitor, a member and a visitor of another role each send `GET /members?q=1&r=%2F`, `/members/login?q=1&r=%2F` and the same query to the other three pages without their slash
- **THEN** the two visitors the guard refuses get, for the first two addresses, exactly the answer (status, headers but `Date`, body) of `/members/nothing` with the same query, not the 308 that would tell the page exists; the member gets a 308 to the page's form with the query as sent (`/members/?q=1&r=%2F`, `/members/login/?q=1&r=%2F`), and every visitor gets that 308 for the unguarded pages (`ui/uitest` `TestSlashOtherFormComesBehindTheChain`)

#### Scenario: The other form behind a guard that answers with the error page
- **WHEN** a slash tree whose guard of `admin` answers `ui.ErrorPage(w, r, 404)` for a visitor it refuses is asked `/admin?q=1&r=%2F` by that visitor and by one it admits, as a document load and as the runtime's navigation in place
- **THEN** the refused visitor gets the 404 answer of `/admin/nothing` with the same query, alike in both loads; the admitted visitor gets the 308 to `/admin/?q=1&r=%2F` as a document load, and as a navigation in place `204` with the redirect answer naming `/admin/?q=1&r=%2F` (`ui/uitest` `TestSlashOtherFormComesBehindTheErrorPageGuard`)

#### Scenario: A group's page
- **WHEN** `GET /dashboard/` is sent to a default tree whose page `/dashboard` is in group `staff`, beside a parameter directory `/{team}` with middleware
- **THEN** the middleware of `staff` runs, not that of `{team}` (`internal/routes/handlertest` `TestMiddlewareHandler`)
