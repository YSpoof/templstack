# Proposal

## Why

A branch was built without a change of its own. The field errors the
framework itself writes for a form (`is not a whole number`, `needs JavaScript
to upload`, and the rest) were fixed English text, so an application in
another language could not word them, and `uitest` could not see a worded one.

## What Changes

- `forms` ADDED "The application words a form's problems": every field error the
  framework writes for a value that does not decode is a `ui.Problem`
  (`NotWholeNumber`, `NotNumber`, `NotYesNo`) with an English default
  (`String()`); `ui.ProblemText(fn)` words them for the request, one function
  for the process; `""` is the default for that field, `nil` restores every
  default; the 422 JSON, the 422 page's `f.Error` and `uitest`'s `FormErrors()`
  carry the final text; a text the application wrote with `ui.Invalid` never
  reaches `fn`; a panic in `fn` is recovered, the default text is used and the
  failure is reported through `OnError`.
- `direct-uploads` ADDED "The application words the problems of stored files":
  `UploadNeedsScript`, `UploadExpired`, `UploadTooLarge` and `UploadFailed` are
  worded the same way; the begin answer carries the worded `UploadFailed` as
  `failed`, the browser shows it when a file fails after begin and falls back to
  its own constant when the answer holds none (and for begin's own 400);
  `UploadTooLarge` is worded in begin's 422.

## Impact

`ui/problemtext.go`, `ui/formserve.go` (`wordProblems`), `ui/formdirect.go`,
`ui/formdirecthooks.go`, `internal/render/formvalues.go` (`Problem`,
`FormValues.Problems`), `browser/formDirect.js`, `docs/formfields.md` ("The
application's words"), `docs/forms.md`, `docs/directuploads.md`,
`docs/packages.md`. Specification only: no code is changed here.
