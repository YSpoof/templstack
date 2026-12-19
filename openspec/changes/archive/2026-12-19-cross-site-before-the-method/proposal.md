# Proposal

## Why

An application tested 18 kinds of address with four unsafe methods, coming
from elsewhere three ways, and found two kinds whose refusal was not the one
answer. At the framework's endpoints the method was read first: a cross-site
`PUT`, `DELETE` or `PATCH` got `405` with `Allow: POST`, a cross-site `POST`
the 403. At the framework's files (runtime modules, views, code modules,
`pages.js`, `exprs.js`, the service worker's files, a `ui.Files` set) any
cross-site unsafe method got `405` with `Allow: GET, HEAD` and no
`Cache-Control`, and a name of no file its 404. Our own table sent only
`POST` to the endpoints and no request to a file. A third kind turned up
while testing: another spelling of a path got its 307 before any check. And
`ui.IsPrefetch` read false for a request with the prefetch header alone,
which the application's middleware tests send.

## What Changes

- A cross-site or foreign-origin request with an unsafe method gets the one
  403 before anything that reads the address or the method: in `checkPost`,
  at the top of `Assets`, in a file set's handler, at the service worker's
  files and before the 307 to another spelling.
- A same-origin request keeps its answer; every 405 of the framework now
  carries `Cache-Control: no-store`, as its 404, 412 and 403 do.
- `ui.IsPrefetch` is true for a `GET` or `HEAD` with
  `X-Templstack-Prefetch: 1`, with the navigate header or without, or with
  `Sec-Purpose: prefetch`; the flash's decline of a prefetch reads the
  runtime's header the same way, and only it.

## Impact

`ui/endpoint.go`, `ui/assets.go`, `ui/files.go`, `ui/serviceworker.go`,
`ui/slash.go`, `ui/navrequest.go`, `ui/flash.go`, `docs/securityanswers.md`,
`docs/middlewareruns.md`, `docs/navigation.md`. No document bytes change.
