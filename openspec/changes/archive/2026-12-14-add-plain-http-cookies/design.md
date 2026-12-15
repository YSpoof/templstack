# Design

## Context

See proposal.md for motivation. Today `wireName` and `newCookie` in
`ui/cookie.go` read only `render.Dev`: development mode gives plain names
without `Secure`, production gives `__Host-` and `Secure`. Every framework
entry creates one request record (`internal/render` `Request`) in `install`,
with the name of the session cookie whose deletion survives a failed answer.
`ui.Hosts` marks the requests it lets through in their context, and
`plainUnguarded` reads that mark to stay silent.

## Goals / Non-Goals

**Goals:**
- A per-request cookie mode: plain for development mode, and for a request
  without TLS that `ui.PlainHTTP` let through; secure otherwise.
- One allowlist implementation for `ui.Hosts` and `ui.PlainHTTP`.

**Non-Goals:**
- A process-wide switch, an option or an environment variable.
- Reading `X-Forwarded-Proto` or trusting a proxy: behind a TLS-terminating
  proxy `r.TLS` is nil, so the documentation says to use `ui.Hosts` there.
- Reading a cookie of the other mode as a fallback.

## Decisions

- One context key for both wrappers. `ui.Hosts` and `ui.PlainHTTP` share one
  function that takes the caller's name for its panics and whether the
  handler is declared plain HTTP; it stores that bool under the existing
  `hostsKey`. The presence of the key means "checked" (silences
  `plainUnguarded`), its value means "declared plain HTTP". Alternative, a
  second key: more code for the same information. When the wrappers nest,
  the inner one decides, as for any context value.
- A rule beside the list. `ui.HostsFunc` and `ui.PlainHTTPFunc` take a
  predicate of the lower-cased `Host` for hosts known only at run time.
  One internal constructor takes the predicate, the caller's name and the
  plain flag; `ui.Hosts` and `ui.PlainHTTP` build theirs from the checked
  list, so the 403, the empty `Host` refusal and the context mark are one
  code. The predicate runs on every request, concurrently; one that lets
  any host through gives up the protection against DNS rebinding, which the
  doc comments say. Alternative, a mutable list: an API for one rule only.
- The record holds the mode. `install` decides once, `render.Dev ||
  r.TLS == nil && declared plain`, and passes it to `render.NewRequest`,
  which keeps it (`PlainCookies()`); the kept cookie's name is computed from
  the same decision. Every cookie name and every cookie built for a request
  then comes from `wireName(plain, name)`, with `plain` from the record, and
  `newCookie` sets `Secure` when the name has the `__Host-` prefix, which
  needs it. Alternative, reading the request's context at
  each call: `sendFlash` has no request, and a record already exists in
  every place that writes or reads a framework cookie (`declinePrefetch`
  runs after `install`).
- The test helpers keep the mode of the process. `uitest.Client` sends HTTPS
  requests (`httptest.NewRequest` with an `https://` target sets `r.TLS`),
  so a handler behind `ui.PlainHTTP(h, "localhost")` answers it with the
  secure form, the form `Client.Cookie`, `Client.SetCookie` and the flash
  reader use. No behaviour change and no new API (until `add-uitest-plain-client`); a test
  proves it.

- The session id depends on the cookie form. Outside development mode the
  id of a plain session cookie is the SHA-256 of `plain:` and the token,
  the secure form's stays the SHA-256 of the token. A token sent in clear
  on a `ui.PlainHTTP` listener, presented as `__Host-session` to a TLS
  listener of the same program that shares the store, then names no
  session there. Development mode keeps today's ids. Alternative, separate
  stores per listener: left to every application, and easy to forget.

## Risks / Trade-offs

- [The session token and every cookie travel in clear over plain HTTP] →
  documented: only on a network the author trusts (a LAN, a VPN); never
  behind a TLS-terminating proxy, where `ui.Hosts` is the right wrapper.
- [A plain cookie of one listener reaches every port of the host name] →
  unchanged rule: one host name per listener. The secure form never reads
  the plain name, so a cookie planted over plain HTTP cannot pass for a
  `__Host-` one.
- [`uitest.New` cannot exercise the plain form] → `uitest.NewPlain` of
  `add-uitest-plain-client` does.
