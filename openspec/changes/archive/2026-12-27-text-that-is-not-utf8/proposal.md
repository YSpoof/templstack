## Why

A string that is not valid UTF-8 reached the browser with U+FFFD in place of
each bad byte while the server computed on the bytes: `len`, `==` and a row's
key differed between the two renders. Links built addresses that answer 404,
and some answers failed silently (a held signal left out of the table, an
in-place 422 with an empty body, a panic for a page with a direct form and a
bad text of `ui.ProblemText`).

## What Changes

- The server refuses to send a value holding such text for the browser to
  compute with; the error names the place and `ui.ValidText`, never the text.
  A page, shard, procedure or form answers 500; a resource's set fails alone;
  a view navigation falls back to the page; a stream's `send` returns the error.
- A held signal the table cannot write fails the render.
- A `ui.Invalid` message or `ui.Again` input with such text is a logged 500; a
  `ui.ProblemText` text leaves the English one and is reported.
- Text that does not travel as a value is shown with U+FFFD; a marker's
  capture on a `csr=false` page is still refused.
- A direct-upload hook's `ui.Invalid` message with such text is a logged 500.
- A link checks its values in time linear in their length.
- New `ui.ValidText`.
- **BREAKING**: a link panics on a string, optional or rest value that is not
  valid UTF-8 (in the browser, on a lone surrogate).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `typed-values`: MODIFIED "Strings are well formed"; ADDED "Text that does
  not travel as a value is shown with U+FFFD", "Making text valid".
- `page-rendering`: ADDED "A value that cannot travel as text fails the page",
  "A held signal that cannot be written fails the render".
- `resources`: MODIFIED "Statuses of a page whose resource fails", "The
  resource endpoint's answer".
- `procedures`: MODIFIED "Results are well-formed text"; ADDED "A stream value
  that is not well-formed text".
- `forms`: MODIFIED "Other errors fail closed", "The application words a
  form's problems".
- `routing`: MODIFIED "Link values escaped and checked".
- `page-views`: MODIFIED "Member v"; ADDED "A view navigation whose read
  cannot travel".

## Impact

`internal/render`, `ui`, `internal/routes` (links); `docs/values.md` and the
guides that name it. Applications regenerate (`links_templstack.go` changes).
A stored value with bad bytes now fails its page: call `ui.ValidText` where
text of unknown origin enters.
