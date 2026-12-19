# Proposal

## Why

The security review of `cross-site-requests-reach-no-chain` approved it and
found three things to close: an endpoint dropped a `Cache-Control: no-store`
its middleware chose for a request the framework screened (a form post or a
page data request to an endpoint); a trusted origin's cross-site request
passed the check before the chain at a page and a path that names no page,
where it gains nothing but runs the application's middleware; and the
redirect writer of a view navigation was given to every page data request
with `X-Templstack-Navigate`, without the frame header.

## What Changes

- An endpoint's answer to a screened request carries exactly the
  `Cache-Control` the chain and the endpoint set; an answer the chain writes
  without reaching the endpoint gets the screen's, as at a path that names
  no page.
- A request its browser marks cross-site reaches application code only at
  an endpoint that admits it: an open one, or a protected one for an origin
  `ui.TrustOrigin` names. Every other address refuses a trusted origin's
  too, as a form post does.
- Only a request with the headers of a view navigation gets its redirect
  answer, whether the address names a page or not.
- `gen.Behind` says it is for generated code only.

## Impact

`ui/behind.go`, `ui/route.go`, `ui/viewnav.go`, `ui/endpoint.go`,
`ui/gen/gen.go`, the fixture `ui/uitest/internal/refresh`, `docs/routing.md`,
`docs/security.md`, `docs/securityanswers.md`.
