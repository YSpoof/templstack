# Proposal

## Why

`one-render-one-refusal` made the framework's own check treat a present but
empty `Sec-Fetch-Site` as cross-site everywhere, while a protected or open
endpoint of a route tree runs only `http.CrossOriginProtection`'s check, which
takes an empty value for a missing header. Under a guard such a request so
told an endpoint from a page or a path that names nothing: two definitions of
cross-site in one rule.

## What Changes

- One definition, the library's: an empty `Sec-Fetch-Site` is a missing one,
  at every address, the development stream included; the `Origin` decides.
  No browser sends an empty value, and a client that sends none passes
  everywhere already, so nothing new is admitted.

## Impact

`ui/endpoint.go` (`crossSite`), `docs/securityanswers.md`, `docs/dev.md`.
