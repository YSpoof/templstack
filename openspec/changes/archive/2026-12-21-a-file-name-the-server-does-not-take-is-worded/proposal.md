# Proposal

## Why

A branch was built without a change of its own. A direct upload's begin
answered a plain 400 for a file name the server does not take, and the browser
showed its English constant at the field, outside `ui.ProblemText`. Yet a real
file can have such a name (a tab or a line break in a Linux file name, a name
over 255 bytes, a lone surrogate that the request's JSON escapes), so the
visitor met an error the application could not word. And a test of a form with
a stored file field could not reach the field errors `UploadExpired` and
`UploadNeedsScript` without hand-built tokens.

## What Changes

- `direct-uploads` MODIFIED "Begin": a name with a control character (tab,
  line break, C1, DEL), over 255 bytes, or with a lone surrogate is answered
  422 with the field error `UploadFailed` at that file's field, before `Begin`
  runs; the 400 is kept for what no browser sends for a real file (no stored
  field, an empty name, `/` or NUL in the name, a type over 255 bytes or not
  printable, a bad size, an unknown member, bad syntax).
- `direct-uploads` ADDED "A file name the server does not take": the 422's
  wording by `ui.ProblemText` for the request, the English default, the
  browser showing it at the field without uploading and leaving the form
  usable.
- `direct-uploads` MODIFIED "The application words the problems of stored
  files": `UploadFailed` is also worded for begin's 422 of such a name; begin's
  400 keeps the browser's English constant.
- `test-helpers` MODIFIED "Stored files in a submission": `uitest.StoredExpired`
  sends a token already expired (`UploadExpired`, function not run) and
  `uitest.StoredAsText` sends text as a browser without JavaScript does
  (`UploadNeedsScript`); a field that is no stored file field fails the test.

## Impact

`ui/formdirecthooks.go` (`decode`, `refuse`, `begin`, `fileName`),
`ui/formdirect.go` (`sealUntil`, the `link.SealStored` seam),
`ui/problemtext.go`, `ui/uitest/direct.go`, `ui/uitest/submit.go`,
`docs/directuploads.md`, `docs/formfields.md`, `docs/testing.md`,
`docs/packages.md`. Specification only: no code is changed here.
