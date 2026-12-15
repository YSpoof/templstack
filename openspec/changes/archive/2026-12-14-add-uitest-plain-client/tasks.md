# Tasks

## 1. Client with an origin

- [x] 1.1 Take a golden of the HTTPS client's request headers per kind before any change (`ui/uitest/headers_test.go`)
- [x] 1.2 Give `Client` an origin URL; `New` keeps `https://localhost`, new `NewPlain(t, h, host)` checks `host` through `link.BadHost` (`badHost` of `ui/hosts.go`); `request`, `Do`, the jar's URL and `With` use the origin
- [x] 1.3 `requestHeaders` sends `Sec-Fetch-Site` only for an `https://` origin; `Origin` where it is today
- [x] 1.4 The plain jar drops `Secure`, `__Host-` and `__Secure-` cookies; `link.CookieName`, `link.TestCookie`, `link.ReadFlash` take `plain`; `Answer` remembers it
- [x] 1.5 Doc comments of `New`, `NewPlain`, `Do`, `Cookie`, `SetCookie`, `Flash`, with the development host rule

## 2. Tests

- [x] 2.1 Plain client against `ui.PlainHTTP`, both modes: cookie, session start/read/end, flash across a redirect (`Answer.Flash` and the next page), call and shard refresh served, forged `Origin` through `Do` answers 403
- [x] 2.2 Plain client against `ui.Hosts`: no framework cookie kept outside development mode, no session on the next request; kept in development mode
- [x] 2.3 Host not in the allowlist: 403; a name host in development mode: 403; a bad host fails `NewPlain`
- [x] 2.4 Recording handler: no TLS, `Host`, no `Sec-Fetch-*`, `Origin` per kind (`Get`, `Navigate`, `Call`, `Submit`, `Refresh`, `Stream`); the HTTPS golden unchanged
- [x] 2.5 Recipe: a shard requested signed out (placement of a signed-in client, `Refresh` by a client without the session, status read)
- [x] 2.6 Recipe: a cookie of the application's own name beside the jar's

## 2b. Local host

- [x] 2b.1 `link.LocalHost` (`localHost` of `ui/treeserve.go`); `requestHeaders` sends `Sec-Fetch-Site` to a local origin; the jar URL of a local client is https and keeps every cookie; `Cookie`, `SetCookie`, `Flash` work behind `ui.Hosts` and `ui.PlainHTTP` (`ui/uitest/plainlocal_test.go`)

## 3. Documentation

- [x] 3.1 `docs/testing.md`: section "Plain HTTP" and the two recipes; `docs/reference.md`: `NewPlain` beside `New`; every touched file at most 800 lines
- [x] 3.2 `openspec validate --all --strict`; `scripts/test.sh -count=1` on the whole repository
