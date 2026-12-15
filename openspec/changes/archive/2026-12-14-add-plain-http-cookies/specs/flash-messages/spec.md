## MODIFIED Requirements

### Requirement: A page with a flash waiting is not fetched ahead
A page request that carries `X-Templstack-Navigate: 1` and
`X-Templstack-Prefetch: 1` and a flash's cookie (`flash`, `__Host-flash`
in the secure form) that holds a flash SHALL be answered `204 No Content` with
`Cache-Control: no-store` only and no body, without running the page, and
SHALL neither set nor delete the flash's cookie, also when a middleware read
the flash. The runtime SHALL drop that answer, report nothing, and fetch the
page on the click.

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

### Requirement: Where a flash does not reach
Outside development mode the flash's cookie SHALL be `Secure` with the
`__Host-` prefix, so a page served over plain HTTP gets no flash by cookie;
the flash event needs no cookie. A handler wrapped in `ui.PlainHTTP` SHALL
get its flash by cookie over plain HTTP: there the cookie is `flash` without
`Secure`. A flash cookie that no render reads within 60 seconds SHALL be
gone.

#### Scenario: Plain HTTP in production
- **WHEN** a program without `TEMPLSTACK_DEV` is served over plain HTTP and a function sets a flash before a redirect
- **THEN** the browser drops the cookie and the next render reads no flash

#### Scenario: Event over plain HTTP in production
- **WHEN** a program without `TEMPLSTACK_DEV` is served over plain HTTP and a form's function sets a flash and calls `cx.Stay()` for a runtime submission
- **THEN** the answer carries `X-Templstack-Flash` and the page gets `templstack:flash`

#### Scenario: Plain HTTP declared
- **WHEN** a program without `TEMPLSTACK_DEV` serves `ui.PlainHTTP(h, "lan.example")` over plain HTTP and a function sets a flash before a redirect
- **THEN** the redirect sets `flash` without `Secure`, the destination's render reads the flash, and its answer deletes `flash`

#### Scenario: Flash never read
- **WHEN** the destination of a redirect does not call `ui.Flashed` and the visitor opens another page two minutes later
- **THEN** that page reads no flash
