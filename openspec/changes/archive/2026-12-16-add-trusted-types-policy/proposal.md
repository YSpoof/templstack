# Proposal

## Why

Under the Content Security Policy directive `require-trusted-types-for
'script'` the browser refuses a plain string at a sink that parses HTML or
loads a script. The runtime defined no Trusted Types policy, so shards,
navigation in place and the service worker failed under that directive,
which strict applications send to close DOM-based cross-site scripting.

## What Changes

- The runtime creates one Trusted Types policy, `templstack`, once per
  document (`browser/trusted.js`). Its HTML rule passes the text unchanged:
  it is the server's own answer to a same-origin request of the runtime. Its
  script URL rule accepts only the service worker's address; it has no
  script rule.
- The three sinks take their values from it: a shard's HTML
  (`parseHtml`), a page fetched for a navigation in place (`parsePage`) and
  the worker's address (`register`).
- A refused policy (a `trusted-types` list without `templstack`) is reported
  in one console error naming the directive to add; the rest of the runtime
  keeps working.
- `examples/csp` sends `require-trusted-types-for 'script'; trusted-types
  templstack`.

## Capabilities

### New Capabilities

### Modified Capabilities

- `browser-runtime`: new requirements "The runtime runs under Trusted Types",
  "The runtime's policy vouches for its own values only" and "A refused
  policy is reported once".
