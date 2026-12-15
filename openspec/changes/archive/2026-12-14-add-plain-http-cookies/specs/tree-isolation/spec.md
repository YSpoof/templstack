## MODIFIED Requirements

### Requirement: Plain HTTP listener
A tree's handler on plain HTTP SHALL accept calls, shard requests and form
submissions whose `Origin` matches `Host`, without `Sec-Fetch-Site`, once
the host passed the allowlist (`allowed-hosts`). Outside development mode the
cookies it sets SHALL keep `Secure` and `__Host-`, which a browser stores
only from a secure origin, unless the handler is wrapped in `ui.PlainHTTP`:
then they SHALL have neither (`sessions`, "Cookie flags").

#### Scenario: Call from the LAN page
- **WHEN** a call reaches `ui.Hosts(lan.Handler(), "192.168.1.5:8081")` with `Host` `192.168.1.5:8081`, `Origin: http://192.168.1.5:8081` and no `Sec-Fetch-Site`
- **THEN** the call runs

#### Scenario: Cookie set on plain HTTP
- **WHEN** a procedure served there calls `ui.SetCookie(cx, "theme", "dark", 0)` outside development mode
- **THEN** the `Set-Cookie` header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Cookie set on plain HTTP declared
- **WHEN** the same procedure is served through `ui.PlainHTTP(lan.Handler(), "192.168.1.5:8081")`
- **THEN** the `Set-Cookie` header is `theme=...; Path=/; HttpOnly; SameSite=Lax`

#### Scenario: In a browser
- **WHEN** headless Chrome opens a plain HTTP page under a host name other than localhost that sets a cookie, starts a session and sets a flash before a redirect
- **THEN** the destination reads all three through `ui.PlainHTTP`, and none through `ui.Hosts`
