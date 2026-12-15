## ADDED Requirements

### Requirement: Cookie form per request
The form of the cookies, plain or secure (`__Host-` and `Secure`), SHALL be
decided per request, and every framework cookie of the request (those of
`ui.SetCookie` and `ui.Cookie`, the session's, the flash's) SHALL be written
and read under the name it gives: a request in one form never reads the
cookie of the other.

#### Scenario: Declared plain HTTP, request with TLS
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme` in a request with TLS through `ui.PlainHTTP(h, "lan.example")`
- **THEN** the header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Session over plain HTTP
- **WHEN** a sign-in through `ui.PlainHTTP` without TLS calls `ui.StartSession`, a later request carries the cookie `session`, and a sign-out calls `ui.EndSession`
- **THEN** the later request's `ui.Session` returns the id, and the sign-out deletes `session`, also when it fails after the call

#### Scenario: The same token gives another session id in the plain form
- **WHEN** a program without `TEMPLSTACK_DEV` gets a token as `session` through `ui.PlainHTTP` without TLS, and the same token as `__Host-session` through `ui.Hosts` with TLS
- **THEN** `ui.Session` returns two different ids, and in each form the id `ui.StartSession` returned is the one `ui.Session` reads on the next request

#### Scenario: Two listeners in one program
- **WHEN** one program serves `ui.Hosts(web.Handler(), "example.com")` over TLS and `ui.PlainHTTP(lan.Handler(), "192.168.1.5:8081")` over plain HTTP
- **THEN** the first sets `__Host-theme` with `Secure` and the second `theme` without it

#### Scenario: A cookie of the other form
- **WHEN** a request through `ui.PlainHTTP` without TLS carries only `__Host-theme`, or a request through `ui.Hosts` carries only `theme`, outside development mode
- **THEN** `ui.Cookie(ctx, "theme")` returns ""

## MODIFIED Requirements

### Requirement: Cookie flags
Every cookie set by the framework SHALL have `Path=/`, `HttpOnly`,
`SameSite=Lax` and no `Domain`. Outside development mode it SHALL also have
`Secure` and its name the prefix `__Host-`. In development mode
(`TEMPLSTACK_DEV=1`), and for a request without TLS that `ui.PlainHTTP` let
through, it SHALL have neither.

#### Scenario: Production
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme`
- **THEN** the header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Development over plain http
- **WHEN** a program with `TEMPLSTACK_DEV=1` sets `theme`
- **THEN** the cookie is named `theme` and has no `Secure`

#### Scenario: Declared plain HTTP
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme` in a request without TLS through `ui.PlainHTTP(h, "lan.example")`
- **THEN** the header is `theme=...; Path=/; HttpOnly; SameSite=Lax`

