## ADDED Requirements

### Requirement: Plain HTTP declaration
`ui.PlainHTTP(next, hosts...)` SHALL do everything `ui.Hosts(next, hosts...)`
does: the same allowlist, the same 403, the same checks of its entries, its
panics naming `ui.PlainHTTP`. It SHALL also declare the handler served over
plain HTTP in production, so that the cookies of its requests without TLS
take their plain form (`sessions`, "Cookie flags").

#### Scenario: Listed host
- **WHEN** `ui.PlainHTTP(h, "lan.example:8081")` gets `Host: LAN.Example:8081`
- **THEN** `h` serves it

#### Scenario: Rebound name
- **WHEN** `ui.PlainHTTP(h, "192.168.1.5:8081")` gets `Host: evil.example:8081`
- **THEN** the response is 403 with no cookie and `h` does not run

#### Scenario: Entry checked
- **WHEN** a program calls `ui.PlainHTTP(h, "http://192.168.1.5:8081")` or `ui.PlainHTTP(h)`
- **THEN** the call panics, naming `ui.PlainHTTP` and, for the first, the entry

### Requirement: Host rule of the application
`ui.HostsFunc(next, allow)` and `ui.PlainHTTPFunc(next, allow)` SHALL be
`ui.Hosts` and `ui.PlainHTTP` with the application's rule instead of a list:
for each request `allow` gets the `Host` header in ASCII lower case, the port
included as sent; true lets the request through with the mark of the list
form, false answers the same 403. A request without `Host` SHALL get 403
without a call of `allow`. A nil `allow` SHALL panic when wrapping, naming the
function.

#### Scenario: Rule asked
- **WHEN** `ui.HostsFunc(h, allow)` gets `Host: LAN.Example:8081`
- **THEN** `allow` gets `lan.example:8081`, and `h` serves the request when it returns true

#### Scenario: Rule refuses
- **WHEN** `allow` returns false
- **THEN** the response is 403 with no cookie and `h` does not run

#### Scenario: No Host
- **WHEN** a request without `Host` reaches `ui.HostsFunc(h, allow)`
- **THEN** the response is 403 and `allow` is not called

#### Scenario: Rule that changes
- **WHEN** `allow` returns true for a host, then false for the same host on a later request
- **THEN** the first request is served and the later one gets 403

#### Scenario: Nil rule
- **WHEN** a program calls `ui.HostsFunc(h, nil)` or `ui.PlainHTTPFunc(h, nil)`
- **THEN** the call panics, naming the function

#### Scenario: Plain HTTP by a rule
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme` behind `ui.PlainHTTPFunc` in a request without TLS, and in one with TLS
- **THEN** the first header is `theme=...` without `Secure`, the second `__Host-theme=...` with `Secure`

#### Scenario: Warning silenced by a rule
- **WHEN** a LAN request without TLS reaches `ui.HostsFunc(lan.Handler(), allow)` and `allow` returns true
- **THEN** no warning about plain HTTP without `ui.Hosts` is logged

## MODIFIED Requirements

### Requirement: Plain HTTP without an allowlist is reported
Outside development mode, the first plain HTTP request that may come through
DNS rebinding and reaches a generated handler without `ui.Hosts` or
`ui.PlainHTTP` around it SHALL log once, at warning level, `ui: Handler()
serves plain HTTP to ADDRESS for host "HOST" without ui.Hosts; wrap it with
ui.Hosts(h, "host:port") against DNS rebinding`: one from an address that is
not a loopback one, or from a loopback one whose `Host` is a name other than
`localhost`.

#### Scenario: LAN request
- **WHEN** a request without TLS from `192.168.1.20` reaches `lan.Handler()`, not wrapped
- **THEN** one warning is logged, and none for later requests

#### Scenario: Proxy on loopback
- **WHEN** a proxy on `127.0.0.1` that ends TLS forwards requests to `web.Handler()` with `Host: localhost:8080`
- **THEN** no warning is logged

#### Scenario: Foreign name resolving to loopback
- **WHEN** a request without TLS from `127.0.0.1` with `Host: evil.example:8080` reaches `web.Handler()`, not wrapped
- **THEN** one warning is logged, naming the host

#### Scenario: Wrapped handler
- **WHEN** the same LAN request reaches `ui.Hosts(lan.Handler(), "192.168.1.5:8081")`
- **THEN** no warning is logged

#### Scenario: Handler declared plain HTTP
- **WHEN** the same LAN request reaches `ui.PlainHTTP(lan.Handler(), "192.168.1.5:8081")`
- **THEN** no warning is logged
