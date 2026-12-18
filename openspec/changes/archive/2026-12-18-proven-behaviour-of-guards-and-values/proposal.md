# Proposal

## Why

Three late merges and one fix proved behaviour of the guards, the values that
leave files out, data blocks in raw text and the generator's limits that the
archived changes `a-middleware-answers-with-the-error-page`,
`test-client-past-the-guards`, `navigation-requests-a-middleware-can-name`,
`values-that-leave-files-out`, `structured-data-in-a-page` and
`aria-states-and-clashing-names` had only stated in part. Each behaviour is a
scenario of the requirement that already states it, now that a test pins it.

## What Changes

- `ui.ErrorPage`: in a slash tree, on a HEAD request, with a 503, after an
  outer `ui.AnswerWithPage`, called twice or after the middleware wrote; the
  stand-in of a test client past the guards answers with the error page of the
  innermost guarded directory of the page's chain (the fix `eaf0483c`), and a
  real guard's call is not reached there.
- Past the guards: a view navigation, an unknown path, the hooks of a direct
  upload, a stream, the placement check, a read that writes.
- `ui.IsDataRequest` and `ui.IsViewNavigation` in a middleware wrapped around
  `Handler()`, with `ui.ServerNavigation(false)` and the default, a cross-site
  request, and in the chains of a batch.
- Values: the server's `Values` gives the initial value whole and the shown
  fields after a refusal; nested and in-slice file fields are left out and the
  decoder refuses them with the field's path.
- Data blocks in raw text: the cases of `formRender.dataBlocks.test.mjs`.
- Known limits, pinned by tests: a bare `aria-hidden` and a spread are not
  warned; clashing names the generator does not read; a clash between two
  imported packages is reported once per importing package;
  `aria-pressed={ strconv.FormatBool(on.Get()) }` is a reactive attribute.

No code changes: `ui/errorpage.go` (`callerErrorPages`) was fixed by
`eaf0483c` and is specified here.

## Capabilities

### Modified Capabilities

- `routing`, `test-helpers`, `typed-values`, `forms`, `templ-integration`,
  `expression-translation`

## Impact

Specs only. Tests: `ui`, `ui/uitest`, `internal/render`, `internal/templgen`,
`browser/test`.
