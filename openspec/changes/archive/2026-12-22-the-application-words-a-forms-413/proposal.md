# Proposal

## Why

A branch was built without a change of its own. The 413 a form answered for a
submission over its limits was a fixed English line, so an application in
another language could not word it for the visitor without JavaScript, whose
browser shows that body as the page. Every other problem the framework writes
for a form was already worded by `ui.ProblemText`.

## What Changes

- `forms` MODIFIED "The application words a form's problems": a new problem,
  `ui.FormTooLarge`, is the whole submission over its form's limits (the body's
  size or the count of fields). The 413 of a document submission and of one in
  place carries the text `ui.ProblemText` returns for it and the field `""`,
  written as plain text; without that text (no function, `""`, or a panic,
  logged as the form's failure) the body is exactly `413 request body too
  large` and a line feed, the bytes of before. The page in place keeps
  `Failed()` `status 413` for a server's 413 and `too large` for the runtime's
  own check (the runtime is unchanged); the 413 of procedures, resources,
  shards and direct-upload hooks is not worded.

No other requirement quotes the form's 413 line: "Limits of a submission" of
`forms` and "Upload limit of a form" and "Limits of the parts" of
`form-uploads` say only that the answer is 413, which stays true.

## Impact

`internal/render/formvalues.go` (`FormTooLarge`, its `String`),
`ui/problemtext.go`, `ui/formserve.go` (`serveForm`), `docs/formfields.md`
("The application's words"), `docs/forms.md`, `docs/formsbrowser.md`,
`docs/packages.md`. Specification only: no code is changed here.
