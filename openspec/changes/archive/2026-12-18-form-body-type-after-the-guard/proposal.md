# Proposal

## Why

`names-answer-alike` left one oracle: a form's own body type was answered 415
before the page's middleware. A URL-encoded and a multipart post to a
candidate name, one of which a declared form refuses with 415 while an
unknown name answers 404 to both, revealed every declared form, guarded or
not. The rule that the guard answers before the declaration's own checks has
no exception.

## What Changes

- A form's own body type (multipart for a form with a file field,
  URL-encoded for another) is answered 415 after the page's chain, for a
  request the chain handed on.
- A body of a type the form does not take is bounded at `FormBodyBytes`
  before the chain, whatever the form's upload limit, and not consumed by the
  framework.
- A directory's middleware may now see a body the form will refuse; a
  middleware that parses it handles its error as for any request.

## Impact

`ui/formserve.go` (`checkForm`, `formBodyType`, `serveForm`),
`docs/forms.md`, `docs/middleware.md`, `docs/security.md`.
