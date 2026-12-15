## ADDED Requirements

### Requirement: A sealed flash cookie
The value of the flash's cookie SHALL be the percent-encoding of
`kind:text`, its expiry and a tag, each after a separator that none of them
can hold. The tag SHALL be a message authentication code of the cookie's
name as sent, the encoded flash and the expiry, under a key of 256 random
bits the process makes once. A tag made for `flash` SHALL NOT verify for
`__Host-flash`, nor the reverse. The value with its name SHALL fit the
framework's bound of a cookie for the longest flash allowed.

#### Scenario: Sealed value
- **WHEN** a form's function calls `ui.Flash(cx, "success", "Saved")` and `cx.Redirect("/items")` in development mode
- **THEN** the 303 sets `flash=success%3ASaved|`, the expiry's digits, `|` and 43 characters of unpadded base64url

#### Scenario: Longest flash
- **WHEN** a flash has a kind of 32 bytes and a text of 1024 bytes whose every byte is percent-encoded
- **THEN** the cookie `__Host-flash` with its sealed value is 3174 bytes, within the bound of 4000

#### Scenario: Planted by a test
- **WHEN** a test calls `uitest.Client.SetCookie("flash", "success:Saved")` and gets a page that calls `ui.Flashed`
- **THEN** the page reads kind `success` and text `Saved`

### Requirement: A sealed flash expires
The expiry SHALL be the decimal unix second at which the flash's life, 60
seconds after the cookie is written, ends. A value read after its expiry
SHALL read as no flash. A redirect that carries the flash on SHALL NOT seal
it again, so its expiry stays the first one.

#### Scenario: Expired flash
- **WHEN** a request carries a value this process sealed for `flash` 61 seconds earlier
- **THEN** `ui.Flashed(ctx)` returns two empty strings, the answer deletes the cookie, and a prefetch with it is answered with the page

#### Scenario: Carried by a redirect
- **WHEN** a redirect 30 seconds after the flash was sealed carries its cookie on to the destination
- **THEN** the redirect sets no cookie, and the destination shows the flash only within 60 seconds of the first seal

### Requirement: The test client reads the flash as the server
`uitest.Client.Cookie("flash")` SHALL return the flash as `kind:text` only
when `ui.Flashed` would read it from the same cookie, else `""`.

#### Scenario: Read by a test
- **WHEN** the jar of a `uitest.Client` holds the flash's cookie unsealed, or sealed for the other form of its name
- **THEN** `Client.Cookie("flash")` returns `""`, as `ui.Flashed` reads no flash

### Requirement: One key per process
The key that seals the flash's cookie SHALL be one per process: a flash
cookie written by another process, or by this program before a restart,
SHALL read as no flash, and the handlers of one program SHALL share the key.
The flash header SHALL need no key.

#### Scenario: Flash of another process
- **WHEN** a redirect of one process sets a flash and the destination is rendered by another process of the same program
- **THEN** the destination's render reads no flash and its answer deletes the cookie

#### Scenario: Two trees of one program
- **WHEN** a flash set before a redirect by one tree's handler reaches another tree's handler of the same program on the same host name
- **THEN** that handler's render reads the flash

## MODIFIED Requirements

### Requirement: Deleting the flash read
When the request carried a cookie `flash` and `ui.Flashed` was called, the
answer SHALL delete the cookie, unless the answer is a redirect, has a 5xx
status, or the render failed. A cookie longer than the framework's bound
of a cookie, whose tag is missing or is not the one this process writes for
the cookie's name, whose expiry is not 1 to 12 digits or has passed, that
does not decode, or whose kind or text breaks the rules of `ui.Flash`,
SHALL read as no flash and be deleted.

#### Scenario: Failed render
- **WHEN** a page reads the flash and a later component fails
- **THEN** the 500 carries no `Set-Cookie` and the next render reads the flash

#### Scenario: Forged cookie
- **WHEN** the request's cookie `flash` holds `%zz`
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Kind that breaks the rule
- **WHEN** the request's cookie `flash` decodes to kind `a b"><x` and text `hi`
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Cookie the program did not write
- **WHEN** the request's cookie `flash` holds `success%3Ahello` without a tag, as another service on the same host name can plant it
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Value that only looks sealed
- **WHEN** the request's cookie `flash` holds `success%3Ahello` with a tag made under another key, made for `__Host-flash`, truncated or altered, with the flash or the expiry altered under the kept tag, with trailing characters after the tag, with a third separator, without the expiry, or with an expiry that is not 1 to 12 digits under its own tag
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

### Requirement: A page with a flash waiting is not fetched ahead
A page request that carries `X-Templstack-Navigate: 1` and
`X-Templstack-Prefetch: 1` and a flash's cookie (`flash`, `__Host-flash`
in the secure form) that holds a flash this process sealed, not expired,
SHALL be answered `204 No Content` with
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

#### Scenario: Prefetch with a cookie the program did not write
- **WHEN** a prefetch of `/items` carries the cookie `flash` with the value `success%3ASaved` and no tag
- **THEN** it is answered with the page, which reads no flash and deletes the cookie
