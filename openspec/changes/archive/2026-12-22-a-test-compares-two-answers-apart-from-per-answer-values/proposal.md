# Proposal

## Why

A test that proves two answers alike (a page its guard refuses and a path
that names nothing, a render and the next one of the same handler) had no
way to compare whole answers: every render carries a token, a nonce, a
session token or a flash expiry of its own, so `==` never held, and a test
that cut those out by hand also cut out the bytes whose difference is the
leak it looks for. Separately, the docs said who gets the error page for a
`GET` or `HEAD` only; the code gives the plain answer to every other method
(a view navigation aside), and that rule was written and tested nowhere.

## What Changes

- `Answer.Stable()` returns the whole answer as one text: the status, one
  line per header value (sorted by name, each name's values in the order
  sent, escaped), a blank line and the body. The text is one-to-one.
- Only what the framework makes anew per answer, read from where it wrote it
  and only in its exact shape, is replaced by `⟦KIND⟧`: the render token, the
  session cookie's token, the flash cookie's seal, a direct upload hook's
  tokens and `expires`, and the script nonce of 16 or more base64 or hex
  characters. Everything else stays as sent, so a difference there shows.
- A `Content-Encoding: gzip` body is compared decoded; one that does not
  decode fails the test.
- The error page goes to a `GET` or `HEAD` whose `Accept` names HTML and to a
  request shaped as a view navigation; every other request gets the plain
  answer whatever its `Accept` names (written down and tested).
- Documented in `docs/testing.md`, `docs/packages.md`, `docs/errorpage.md`,
  `docs/securityanswers.md`.

## Capabilities

### Modified Capabilities

- `test-helpers`: added requirement "Comparing two answers".
- `routing`: "An error answer follows Accept" (the requests that get the
  plain answer, two scenarios).

## Out of scope

Comparing answers by field; a placeholder for a value of the application's
own; other content encodings than gzip; ignoring `Date`.
