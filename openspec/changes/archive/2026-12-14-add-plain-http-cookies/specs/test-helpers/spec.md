## ADDED Requirements

### Requirement: Cookies of a handler declared plain HTTP
A client's requests are HTTPS, so a handler wrapped in `ui.PlainHTTP` SHALL
answer them with the cookies of the secure form, which `c.Cookie`,
`c.SetCookie` and `a.Flash()` use too.

#### Scenario: Handler declared plain HTTP
- **WHEN** a client of `ui.PlainHTTP(h, "localhost")` sets and reads cookies, signs in and reads a redirect's flash, outside development mode
- **THEN** `c.Cookie`, `c.SetCookie` and `a.Flash()` work as for `ui.Hosts(h, "localhost")`
