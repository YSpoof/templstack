## Why

An audit of the server side and of the generator's command changed behaviour
without a change in `openspec/`: a form's body and page URL, a chain's own
answer at a module's address, marks and packages the route tree did not see,
the files the command writes, a resource's arguments, and the test helpers. Later audits added a bound on a form's action, path values that are not UTF-8, guards in files the generator does not read and the text of a 400.

## What Changes

- A URL-encoded submission is decoded as sent also after the page's
  middleware read it; one a handler outside the framework read is 400 and
  logged. A page URL a browser would take to another origin is 400 before
  the function.
- **BREAKING**: what a chain writes itself for a code module or a guarded
  view is `no-store` unless it set a `Cache-Control`.
- A tree serves a view name when any view of it is an `ssr=false` page's.
- **BREAKING**: `//templstack:` with white space before the word, and a
  comment that reads as a middleware or attach mark, stop generation.
- A package below a guarded directory that the tree was not given is behind
  its guard for the generator too.
- **BREAKING**: a hand-written file or a directory at a generated name stops
  the run.
- The compiler cache must be private; `templstack daisyui` reads regular
  files only and follows the umask.
- A resource argument with text that is not UTF-8 behind an optional value
  ends the render with 400.
- `uitest`: `With` keeps the placements, `Follow` reads a `Location` as a
  browser does, `From` refuses a sibling name under `.localhost`.
- On an address too long for a submission a form's action is
  `?_long=1&_form=NAME`, answered 414; `_long` is a reserved query name.
- **BREAKING**: a path value that is not UTF-8 names no page.
- **BREAKING**: generation fails for a middleware or attach mark in a file the
  generating build leaves out, unless a read file of the directory marks the
  same function; a pair's marks are the same. The generator refuses
  misspelled marks in every package with templates.
- Every route tree above a package guards its components; a generated file
  with CR LF line breaks or left empty is the generator's.
- A 400 for a body quotes at most 40 characters of what the client sent (a
  shard instance or signal identity whole, at most 67) and never a reader's
  error.
- The frame digest leaves out a form's action also in its short form.
- `uitest`: `InPlaceValues` and `SentBack`; `FormErrors` reads a 422 with the
  values; what a page announces is read from the runtime's script elements.
- A scenario of `forms` names `FieldTexts`, not the removed `FieldSent`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: ADDED the two requirements on a URL-encoded body and one on a
  long address; MODIFIED the default destination, where a form posts, the
  browser's action and how it follows the address, `ui.Action`'s checks and
  the values after `ui.Again`.
- `guarded-code`: ADDED a package the tree was not given, a guard in a left-out
  file, the trees above a package and the generator's attachments; MODIFIED a
  code module's chain.
- `page-views`: MODIFIED where views are served.
- `client-navigation`: MODIFIED the frame and a form's action.
- `routing`: ADDED marks that would mark nothing and hand-written files at
  generated names; MODIFIED a refused name, paths judged as escaped, endpoints
  and link values.
- `resources`: ADDED what a 400 says of a refused body, for every endpoint;
  MODIFIED the statuses of a failing read.
- `styles`: ADDED the private compiler cache; MODIFIED vendoring daisyUI.
- `test-helpers`: ADDED what a page announces; MODIFIED subtests, following a
  redirect, `From`, submitting a form and its answers.

## Impact

`ui` (forms, code and view modules), `ui/uitest`, `browser/formAction.js`, `internal/routes`, `internal/templgen`,
`internal/render`, `internal/styles`, `cmd/templstack`. An application
removes reads of a form's body from wrappers outside the framework, writes
every mark as `//templstack:word`, and renames a hand-written file at a
generated name.
