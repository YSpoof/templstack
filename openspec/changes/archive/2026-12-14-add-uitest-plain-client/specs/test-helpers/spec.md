## ADDED Requirements

### Requirement: A client of a plain HTTP page
`uitest.NewPlain(t, h, host)` SHALL return a client as `New` does whose
origin is `http://host`, as a browser on a plain HTTP page. `host` SHALL pass the checks of an entry of `ui.Hosts`, else the
test fails naming `uitest.NewPlain`. Its requests SHALL carry no TLS, `Host:
host` and the scheme `http`. `c.With(t)` SHALL keep the origin.

#### Scenario: Host not in the allowlist
- **WHEN** a plain client of another host gets a page of `ui.PlainHTTP(h, host)`
- **THEN** the answer is 403

#### Scenario: Bad host
- **WHEN** a test calls `NewPlain` with `http://lan.example`
- **THEN** the test fails naming `uitest.NewPlain` and the entry rule

### Requirement: What a plain client's requests carry
A client of `NewPlain` on a host that is not local SHALL send no `Sec-Fetch-Site`, `Sec-Fetch-Mode`,
`Sec-Fetch-Dest` or `Sec-Fetch-User` header, as a browser sends none to an
origin that is not trustworthy, and `Origin: http://host` on the requests
where the HTTPS client sends `Origin`. Its other headers SHALL be those of
the HTTPS client.

#### Scenario: Plain client's headers
- **WHEN** a plain client of `192.168.1.5:8080` gets, navigates, calls, submits, refreshes and opens a stream
- **THEN** no request carries TLS or a `Sec-Fetch-*` header, each has `Host: 192.168.1.5:8080`, and each POST carries `Origin: http://192.168.1.5:8080`

#### Scenario: Cross-origin check by Origin and Host
- **WHEN** a plain client calls a procedure and refreshes a shard, and sends a call through `Do` with the `Origin` of another host
- **THEN** the call and the refresh are served and the forged call answers 403

### Requirement: Cookies of a plain client
The jar of a client of `NewPlain` on a host that is not local SHALL NOT store a cookie with `Secure` or
a `__Host-` or `__Secure-` name, as a browser on that origin. Its `c.Cookie`,
`c.SetCookie` and `a.Flash()` SHALL use the plain name, and a planted cookie
SHALL have no `Secure`.

#### Scenario: Handler declared plain HTTP
- **WHEN** a plain client of `ui.PlainHTTP(h, host)` sets a cookie, signs in, reads the session, signs out and reads a redirect's flash, in either mode
- **THEN** every step works as for the HTTPS client, under the plain names

#### Scenario: Handler of plain HTTP behind Hosts
- **WHEN** a plain client of `ui.Hosts(h, host)` signs in outside development mode
- **THEN** the jar keeps no framework cookie and the next page has no session

### Requirement: A client of a local host
A client of `NewPlain` whose host is local (`localhost`, a name under
`.localhost`, a loopback address) SHALL behave as a browser on that page,
which treats it as a secure context without TLS: its requests carry no TLS,
`Host: host`, and the headers of the HTTPS client's requests per kind but
for `Origin: http://host`, `Sec-Fetch-*` included; its jar keeps `Secure`,
`__Host-` and `__Secure-` cookies. A host that is not local SHALL keep the
behavior above.

#### Scenario: Foreign origin and host
- **WHEN** a local client sends a call through `Do` with another host's `Origin`, or a client of an unlisted host gets a page behind `ui.HostsFunc`
- **THEN** the answer is 403

#### Scenario: LAN host
- **WHEN** a plain client of `192.168.1.5:8080` sends any request
- **THEN** it carries no `Sec-Fetch-*` header, as before

### Requirement: Cookies of a local host's client
`c.Cookie` of a `NewPlain` client of a local host SHALL read the secure
name if the jar holds it, else the plain one; `c.SetCookie` SHALL plant both
forms and `a.Flash()` SHALL read either, so a test works behind `ui.Hosts`,
`ui.HostsFunc` and `ui.PlainHTTP`. A cookie the handler sets SHALL replace
the other form of the same name.

#### Scenario: Local tool behind Hosts
- **WHEN** a client of `127.0.0.1:47600` signs in, sets and plants a cookie, and reads a redirect's flash behind `ui.Hosts(h, "127.0.0.1:47600")`
- **THEN** the session and the cookies are there on the next request, in the secure form outside development mode, and the call passes the cross-origin check through `Sec-Fetch-Site`

#### Scenario: Local tool behind PlainHTTP
- **WHEN** the same steps run behind `ui.PlainHTTP(h, "127.0.0.1:47600")`
- **THEN** they work under the plain names

## MODIFIED Requirements

### Requirement: Cookies between requests
A client of `New` SHALL keep the cookies its answers set, the `Secure` ones
with the `__Host-` prefix included, send them with later requests, and drop
deleted ones. `c.Cookie(name)` SHALL return the value as `ui.Cookie` reads
it, "" when there is none; `c.SetCookie(name, value)` SHALL store it as
`ui.SetCookie` writes it, the session's name included. The name is given
without a prefix in either mode. Two clients SHALL share no cookie.

#### Scenario: Signed in outside development mode
- **WHEN** a client calls a procedure that starts a session and then gets a page that reads it
- **THEN** the page sees the session

#### Scenario: Same test in both modes
- **WHEN** a test calls `c.SetCookie("theme", "dark")` and gets a page that reads `ui.Cookie(ctx, "theme")`, with and without `TEMPLSTACK_DEV=1`
- **THEN** the page reads `dark` in both runs

#### Scenario: Another visitor
- **WHEN** a second client gets the same page
- **THEN** it carries no cookie of the first

#### Scenario: Jar of a plain client
- **WHEN** a plain client gets a page whose answer sets a `Secure` cookie and a `__Host-` cookie beside a plain one
- **THEN** the next request carries only the plain cookie

### Requirement: Any other request
`Do(r)` SHALL send `r` with its method, path, headers and body, made a
request to the client's origin (HTTPS to `localhost`, or `http://host` for a
plain client), with the client's `Header` under its own headers. It SHALL
add the jar's cookies unless `r` has a `Cookie` header, keep the cookies of
the answer, and add no other header. Through `Do` of the HTTPS client the
development host refusal cannot be reached, as the host is replaced.

#### Scenario: Call without the runtime's header
- **WHEN** a test sends a POST to a procedure's endpoint through `Do` without `X-Templstack-Request`
- **THEN** the answer is 403

#### Scenario: Planted cookie
- **WHEN** a test sends a request through `Do` with its own `Cookie` header
- **THEN** the handler receives that header and none of the jar's cookies
