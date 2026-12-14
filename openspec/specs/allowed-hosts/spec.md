# allowed-hosts Specification

## Purpose

Lets a program refuse every request whose `Host` it does not serve, so that a
page of another site cannot reach a plain HTTP listener under a name of its
own that resolves to the listener's address (DNS rebinding).

## Requirements

### Requirement: Host allowlist
`ui.Hosts(next, hosts...)` SHALL pass a request to `next` only when its
`Host` header equals an entry, ignoring ASCII case, port included as sent;
every other request, one without `Host` too, SHALL get 403 before anything
runs, with no cookie. `X-Forwarded-Host` SHALL never be read. `Origin` needs
no check of its own: for a listed `Host` the cross-origin protection already
requires `Origin` to equal `Host`.

#### Scenario: Rebound name
- **WHEN** a request reaches `ui.Hosts(lan.Handler(), "192.168.1.5:8081")` with `Host: evil.example:8081` and `Origin: http://evil.example:8081`
- **THEN** the response is 403 and nothing of `lan` runs

#### Scenario: Listed host
- **WHEN** a request reaches the same handler with `Host: 192.168.1.5:8081`
- **THEN** `lan.Handler()` serves it

#### Scenario: Same address without the port
- **WHEN** a request reaches the same handler with `Host: 192.168.1.5`
- **THEN** the response is 403

#### Scenario: Case of a name
- **WHEN** `ui.Hosts(h, "lan.example:8081")` gets `Host: LAN.Example:8081`
- **THEN** `h` serves it

#### Scenario: Trailing dot
- **WHEN** `ui.Hosts(h, "lan.example:8081")` gets `Host: lan.example.:8081`
- **THEN** the response is 403

#### Scenario: Default port
- **WHEN** `ui.Hosts(h, "lan.example")` gets `Host: lan.example`, as a browser sends for `http://lan.example/`
- **THEN** `h` serves it, and `Host: lan.example:80` gets 403

#### Scenario: Default port written in the entry
- **WHEN** `ui.Hosts(h, "lan.example:80")` gets `Host: lan.example`
- **THEN** the response is 403: `ui.Hosts` does not know the listener's scheme, so it accepts the entry, which matches only a browser that sends the port (HTTPS on port 80), and the documentation says to list the name without the scheme's default port

#### Scenario: IPv6 address
- **WHEN** `ui.Hosts(h, "[fe80::1]:8081")` gets `Host: [FE80::1]:8081`
- **THEN** `h` serves it

#### Scenario: No Host
- **WHEN** an HTTP/1.0 request without `Host` reaches `ui.Hosts(h, "lan.example")`
- **THEN** the response is 403

#### Scenario: Forwarded host
- **WHEN** a request with `Host: evil.example` and `X-Forwarded-Host: lan.example` reaches `ui.Hosts(h, "lan.example")`
- **THEN** the response is 403

### Requirement: Allowlist entries are checked when wrapping
`ui.Hosts` SHALL panic, naming the entry, when it gets no entry, or an entry
that is not an ASCII host name (punycode for other names), an IPv4 address or
a bracketed IPv6 address, each with an optional port: empty, with a scheme,
a path, user information, a query, a wildcard, a trailing dot, an IPv6 zone,
an address not in its canonical form, or a name outside ASCII.

#### Scenario: Entry with a scheme
- **WHEN** a program calls `ui.Hosts(h, "http://192.168.1.5:8081")`
- **THEN** the call panics, naming the entry

#### Scenario: IPv6 zone
- **WHEN** a program calls `ui.Hosts(h, "[fe80::1%eth0]:8081")`
- **THEN** the call panics: browsers send no zone

#### Scenario: Name outside ASCII
- **WHEN** a program calls `ui.Hosts(h, "café.example")`
- **THEN** the call panics, asking for the punycode form, which browsers send

#### Scenario: Address not canonical
- **WHEN** a program calls `ui.Hosts(h, "[fe80:0:0::1]:8081")`
- **THEN** the call panics, naming the canonical form `[fe80::1]:8081`

#### Scenario: No entry
- **WHEN** a program calls `ui.Hosts(h)`
- **THEN** the call panics

### Requirement: Without an allowlist
A handler that no `ui.Hosts` wraps SHALL answer as before, whatever its
`Host`; in development mode the existing check of local names SHALL still
apply.

#### Scenario: Handler without the wrapper
- **WHEN** `web.Handler()` alone gets a request with `Host: evil.example` outside development mode
- **THEN** the page is served as before

### Requirement: Plain HTTP without an allowlist is reported
Outside development mode, the first plain HTTP request that may come through
DNS rebinding and reaches a generated handler without `ui.Hosts` around it
SHALL log once, at warning level, `ui: Handler() serves plain HTTP to
ADDRESS for host "HOST" without ui.Hosts; wrap it with ui.Hosts(h,
"host:port") against DNS rebinding`: one from an address that is not a
loopback one, or from a loopback one whose `Host` is a name other than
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

### Requirement: Loopback listeners need the allowlist too
The documentation and the examples SHALL wrap a plain HTTP listener on a
loopback address in `ui.Hosts`, as any other plain HTTP listener.

#### Scenario: Local server of a desktop application
- **WHEN** `examples/listeners` serves its site on `127.0.0.1:8080` and a request arrives there with `Host: evil.example:8080`
- **THEN** the response is 403
