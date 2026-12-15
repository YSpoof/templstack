# Tasks

## 1. Wrapper and cookie mode

- [x] 1.1 Share the allowlist of `ui.Hosts` with a new `ui.PlainHTTP` that marks its requests; verify with `TestHosts`-style cases and panic cases naming `ui.PlainHTTP` in `ui/hosts_test.go`
- [x] 1.2 Keep the cookie mode in the request record (`render.NewRequest`), decided in `install`; make `wireName` take it at every call site (cookies, session, flash, prefetch decline, test readers) and `newCookie` set `Secure` from the name's prefix; verify names and flags in dev, production, `PlainHTTP` without and with TLS in `ui/plaincookie_test.go` and `internal/render/request_test.go`
- [x] 1.3 Test session start, read and end (with the kept deletion on a failed answer) and a flash over a redirect through `ui.PlainHTTP`; two handlers in one process, each keeping its form; a cookie of one form not read by the other; verify with `scripts/test.sh` on `./ui/...`
- [x] 1.4 Test that `ui.PlainHTTP` silences `plainUnguarded` (`TestPlainUnguarded`) and that `TestPlainHTTPListener` sets a plain cookie through `ui.PlainHTTP`
- [x] 1.5 Test `uitest.Client` against `ui.PlainHTTP(h, "localhost")`: `Cookie`, `SetCookie`, a session and `a.Flash()` work; update doc comments of `ui/uitest`
- [x] 1.6 Update the doc comments that state the old rule (`ui/cookie.go`, `ui/flash.go`, `ui/session.go`, `ui/hosts.go`)
- [x] 1.7 Bind the session id to the cookie form: outside development mode the id of a plain session cookie is the SHA-256 of `plain:` and the token; verify with `TestPlainHTTPSessionID` (same token, other id behind `ui.Hosts` with TLS and `ui.PlainHTTP` without; `StartSession`'s id read back by `Session` in both forms; development mode unchanged)

- [x] 1.8 Add `ui.HostsFunc` and `ui.PlainHTTPFunc` on one internal constructor shared with the list forms; verify with `TestHostsFunc` (lower-cased host with port, 403 without `next`, empty `Host` without a call, nil panic naming the function, a changing answer), `TestPlainUnguarded` and `TestPlainHTTPCookieForm` rows, and `TestExportedNames`

## 2. Browser proof

- [x] 2.1 Add a Chrome test in `browser/e2e` (`plainhttp_e2e_test.go`) that opens a plain HTTP host name other than localhost: with `ui.PlainHTTP` a cookie, a session and a flash across a redirect survive; with `ui.Hosts` none does; verify with `scripts/e2e.sh -run TestPlainHTTPInTheBrowser`

## 3. Example and documentation

- [x] 3.1 `examples/listeners`: the LAN listener declares `ui.PlainHTTP` and its page starts and shows a session; regenerate `lan`; update its README, `main.go` comments and test; verify with `scripts/test.sh` on the example
- [x] 3.2 Update `docs/sessions.md` ("Flags"), `docs/listeners.md`, `docs/security.md`, `docs/reference.md`, `docs/server.md`; verify every touched file is at most 800 lines with `wc -l`

## 4. Integration

- [x] 4.1 `openspec validate --all --strict` and `nice -n 19 ionice -c3 scripts/test.sh -count=1` pass
