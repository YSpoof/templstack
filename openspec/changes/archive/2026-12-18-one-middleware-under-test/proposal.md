# Proposal

## Why

`PastGuards` was built to put a test past a directory's guards; it also
serves the other test, of one middleware alone. That use, and three guards
around it, were built and tested without a change:

- `PastGuards(mw)` runs one middleware on a routed request of every kind, and
  the helpers a middleware calls work inside it;
- a test that sends its requests to a path whose directory has no middleware
  ran no stand-in and proved nothing, and passed;
- the tests of `DirectHook` left its bodies, other targets and copies open;
- the ARIA warning reads values it did not say, and nested literals;
- a second `ui.ErrorPage` call from another middleware of one chain, and
  under concurrency, was not pinned.

## What Changes

- `PastGuards(mw)` is documented as a unit test of one middleware: the kind
  of request, `AnswerWithPage`, `ErrorPage`, `SetCookie`, `OncePerRequest`
  and what is handed on.
- A client past the guards none of whose requests reached a directory's
  middleware chain, though one succeeded, fails the test at its end.
- `DirectHook`: the three body forms, an unencodable body, a page or form
  that is no upload, copies.
- The ARIA literal: which values warn, where the literal may be written.
- `ui.ErrorPage` called by two middleware of one chain.

## Capabilities

### New Capabilities

### Modified Capabilities

- `test-helpers`: "A client past the guards", "One hook request of a direct
  upload".
- `templ-integration`: "An ARIA state written without a value is warned".
- `routing`: "A middleware answers with the error page".

## Impact

`ui/uitest/client.go`, `ui/uitest/pastguards.go`, `ui/uitest/standin.go`;
`docs/testing.md`. Tests only for the rest.
