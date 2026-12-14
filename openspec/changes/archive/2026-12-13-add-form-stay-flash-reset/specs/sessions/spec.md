# Spec Delta

## MODIFIED Requirements

### Requirement: Cookies reach the answer
Cookies set during a request SHALL be sent with its answer, once per name
with the last value: with a page, a redirect answer, a procedure result, a
shard response, a form submission's answer, and an endpoint's own answer. A
flash (`flash-messages`) SHALL be the exception: a new one SHALL be sent as a
cookie only as `flash-messages` says, with a redirect answer or for the next
render.

#### Scenario: Cookie with a redirect
- **WHEN** a page render sets `theme` and renders `ui.Redirect("/")`
- **THEN** the 303 carries the cookie

#### Scenario: Sign-out by procedure
- **WHEN** a procedure calls `ui.EndSession(cx)` and `cx.Redirect("/")`
- **THEN** the 204 answer carries the deletion

#### Scenario: Flash with a procedure result
- **WHEN** a procedure sets `theme`, calls `ui.Flash(cx, "info", "x")` and returns a result without a redirect
- **THEN** the 200 carries `theme`, no cookie `flash`, and the flash in `X-Templstack-Flash`

### Requirement: Cookie names and values
A value SHALL be percent-encoded when set and decoded when read; a value that
does not decode, that is not the encoding the framework writes, or that is not
UTF-8 SHALL read as `""`. A name that is not an HTTP token, a name that starts
with `__Host-` or `__Secure-` in any case, the reserved names `session` and
`flash`, or a name (its prefix included) and encoded value over 4000 bytes together SHALL panic with a message that names the
cookie; `ui.Cookie` SHALL refuse the same names.

#### Scenario: Any text
- **WHEN** a cookie is set to `a; b=é`
- **THEN** `ui.Cookie` reads `a; b=é` back

#### Scenario: Malformed value
- **WHEN** the request's cookie holds `%zz`
- **THEN** `ui.Cookie` reads `""`

#### Scenario: Reading the session's cookie
- **WHEN** `ui.Cookie(ctx, "session")` is called
- **THEN** it panics naming the reserved name

#### Scenario: Reserved name
- **WHEN** `ui.SetCookie(ctx, "session", "x", 0)` is called
- **THEN** it panics naming the reserved name

#### Scenario: Flash's cookie
- **WHEN** `ui.SetCookie(ctx, "flash", "x", 0)` or `ui.Cookie(ctx, "flash")` is called
- **THEN** it panics naming the reserved name and `ui.Flash`
