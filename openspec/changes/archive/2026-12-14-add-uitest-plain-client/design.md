# Design

## Context

See proposal.md. `uitest.Client` builds every request in one place
(`request`, plus `Do`) against the constant origin `https://localhost`; the
headers a browser and its runtime send come from `link.RequestHeaders`
(`ui/testwire.go`), and the cookie names and forms from `link.CookieName`
and `link.TestCookie` (`ui/testread.go`). The jar is a `net/http/cookiejar`
keyed on `https://localhost/`.

## Goals / Non-Goals

**Goals:**
- One client type with an origin: `New` gives `https://localhost`,
  `NewPlain` gives `http://host`. No copy of the request building.
- The requests and the jar of a browser on a plain HTTP page outside
  localhost.

**Non-Goals:**
- A client of any other origin (another HTTPS host). A plain page on the
  local machine is a `NewPlain` host with its own rule (see below).
- Any change to what the HTTPS client sends or keeps.

## Decisions

- The client holds its origin as a URL (scheme and host). `request`, `Do`,
  the cookie URL of the jar and the `Origin` header derive from it.
- `requestHeaders(kind, origin)` sends `Sec-Fetch-Site` only for an
  `https://` origin: a browser sends `Sec-Fetch-*` to trustworthy origins
  only. `Origin` stays where it is today, with the client's origin.
- The jar of a plain client drops, before storing, every `Set-Cookie` with
  `Secure` or a `__Host-` or `__Secure-` name (case-insensitive), as a
  browser does on a non-secure origin. The filter is in `serveTo`, the one
  place answers' cookies reach the jar. Go's jar alone would keep them.
- `link.CookieName`, `link.TestCookie` and `link.ReadFlash` take a `plain`
  flag: a plain client's names are plain whatever the mode, its planted
  cookie has no `Secure`; the HTTPS client passes false and gets today's
  results. `Answer` remembers the flag of the client that made it.
- `host` is checked by `badHost` of `ui/hosts.go` through a new
  `link.BadHost`, and a bad one fails the test naming `uitest.NewPlain`.
- Development mode: `refuseDevHost` serves only an IP address, `localhost`,
  a name ending in `.localhost` or a name of `TEMPLSTACK_DEV_HOSTS`, so a
  plain client of another name gets 403 there; the doc comment says so.

- A local host (`localHost` of `ui/treeserve.go`, through `link.LocalHost`)
  makes `NewPlain` a secure context as in a browser: `requestHeaders` sends
  `Sec-Fetch-Site` to an `https://` or a local origin; the jar is keyed on
  the `https` form of the origin, since Go's jar withholds `Secure` cookies
  from `http` URLs, and stores every cookie. The handler decides the cookie
  names (secure behind `ui.Hosts`, plain behind `ui.PlainHTTP` or in
  development mode), which the client cannot know, so `SetCookie` plants
  both forms, `Cookie` and `Flash` read the secure one first, and a cookie
  the handler sets expires the other form of its name in the jar, so a
  planted twin never outlives the handler's value. Development mode: the
  rules are unchanged.

## Risks / Trade-offs

- `ui/testread.go` is also edited by `add-plain-http-cookies`:
  `testCookie` only passes `plain` on to the name; `newCookie` sets `Secure`
  from the `__Host-` prefix.
