# Proposal

## Why

The last batch refused a cross-site unsafe request before a redirect rule
of `ui.Rules` answered. That broke a moved open endpoint: an identity
provider's form post (OIDC `form_post`, SAML ACS) or a 3-D Secure return
sent to an old address that a rule redirects got 403, a trusted origin
too. It bought nothing: a rule answers every method, so a cross-site `GET`
shows it already, a 307 or 308 destination runs its own check, and a 301,
302 or 303 becomes a `GET` the other site could make itself.

## What Changes

- A redirect rule answers every request again, a cross-site one included.
- The refusal stays before the 307 to another spelling of a path, which the
  framework makes.

## Impact

`ui/rules.go`, `docs/rules.md`, `docs/securityanswers.md`.
