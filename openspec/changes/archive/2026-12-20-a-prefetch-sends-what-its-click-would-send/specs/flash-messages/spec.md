## MODIFIED Requirements

### Requirement: A page with a flash waiting is not fetched ahead
A page request that carries `X-Templstack-Navigate: 1` and
`X-Templstack-Prefetch: 1` and a flash's cookie (`flash`, `__Host-flash`
in the secure form) that holds a flash this process sealed, not expired,
SHALL be answered `204 No Content` with
`Cache-Control: no-store` only and no body, without running the page, and
SHALL neither set nor delete the flash's cookie, also when a middleware read
the flash. The same SHALL hold for the page data request of a page the browser
renders from its view, a `POST` that carries `X-Templstack-Prefetch: 1`: it is
answered `204` with `Cache-Control: no-store` only, without a body, without
`X-Templstack-Page`, before any read runs and without running the page, and
leaves the cookie. The runtime SHALL drop that answer, report nothing, and
fetch the page on the click, by the request the click sends.

#### Scenario: Prefetch with a flash waiting
- **WHEN** a hover prefetch of `/items` carries the cookie `flash` with kind `success` and text `Saved`
- **THEN** the answer is a 204 with `Cache-Control: no-store`, the page function does not run, and the flash's cookie is neither set nor deleted

#### Scenario: The click shows the flash
- **WHEN** the visitor then clicks the link to `/items`
- **THEN** the runtime fetches `/items` without `X-Templstack-Prefetch`, the page shows the flash, and the answer deletes the cookie

#### Scenario: Prefetch with a cookie that holds no flash
- **WHEN** a prefetch of `/items` carries the cookie `flash` with the value `%zz`
- **THEN** it is answered with the page, which reads no flash and deletes the cookie

#### Scenario: Prefetch without a flash
- **WHEN** a prefetch of `/items` carries no cookie `flash`
- **THEN** it is answered with the page, as the click's fetch would be, and the click uses it

#### Scenario: Prefetch over plain HTTP declared
- **WHEN** outside development mode a prefetch of `/items` without TLS through `ui.PlainHTTP` carries the cookie `flash` holding a flash
- **THEN** the answer is a 204 with `Cache-Control: no-store`

#### Scenario: Prefetch with a cookie the program did not write
- **WHEN** a prefetch of `/items` carries the cookie `flash` with the value `success%3ASaved` and no tag
- **THEN** it is answered with the page, which reads no flash and deletes the cookie

#### Scenario: The data request of a view fetched ahead
- **WHEN** the page data request of `/posts/3`, a page with a view, carries `X-Templstack-Prefetch: 1` and the cookie `flash` with a flash this process sealed; then the click's request, unmarked, carries the same cookie; then a prefetch carries no cookie
- **THEN** the first is a 204 with `Cache-Control: no-store` only, no body, no cookie set and no `X-Templstack-Page`, and neither the page function nor a read ran; the second shows the page with the flash and sets one cookie; the third is a 200 with the frame document (`X-Templstack-View: 1`) (`ui` `TestFlashPrefetchDeclinedDataRequest`)
