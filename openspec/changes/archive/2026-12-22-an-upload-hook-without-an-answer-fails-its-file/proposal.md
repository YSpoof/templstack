# Proposal

## Why

A branch was built without a change of its own. A direct-upload hook (`begin`,
`sign`, `complete`) that got no answer failed the whole submission with
`Failed()` `timeout` and an event, a fixed 30 seconds for every form; a
`complete` that checks a large object at a slow store needed more, and a lost
hook showed the visitor no error at the file. Now a hook with no answer fails
its file as a part that failed for good does, the form declares how long its
hooks wait, and the application's words for a file not uploaded reach the
field before `begin` answers. No spec states this yet.

## What Changes

- `direct-uploads` MODIFIED "Failed uploads" (a hook with no answer is one of
  them: the field's error, `Failed()` empty, no event, uploads begun aborted)
  and "Hook requests have a time limit" (the form's `HookLimit`, a lost `sign`
  asked again, silent cancel/release, a second submission dropped, a lapse belongs to its
  submission, tests renamed), "Declared file names" and "The application
  words the problems of stored files" (a begin 400 or a begin without an
  answer shows the table's words).
- `direct-uploads` ADDED "An answered hook keeps its outcome" (statuses,
  `malformed response`, a redirect is an answer: `redirect: "manual"`,
  `redirect refused`), "A form's direct uploads declare how long their hooks
  wait" (`ui.DirectUpload`'s `HookLimit`, the tenth member of the marker and
  of the descriptor, the cap, kind `upload` of `uitest.DeclaredTimeLimits`),
  "The page carries the words of a file not uploaded" (member `u`), "The words
  of direct uploads follow the page shown" and "A page words a direct form as
  that form" (`ui.FormName`, `ProblemText` while a page renders, `Failure`
  status 0).
- `forms` MODIFIED "A gate tells the form a POST addresses",
  "A form declares its time limit",
  "The marker and the descriptor carry the action" (ten members accepted,
  eleven refused) and "Descriptors of the forms of a page in its table".
- `browser-runtime` MODIFIED "Every request the runtime sends ends" and
  "A test's cap shortens the limit timers" (a hook of direct uploads past its
  limit, capped or not, fails its file, no `timeout`; a hook's `HookLimit` is
  capped as `min(declared, cap)`).
- `test-helpers` MODIFIED "A test caps the time limits of its pages" and
  "A test lists the declared time limits" (kind `upload`, five kinds).
- Not modified here: "The application words a form's problems" (`forms`), which
  the active change `the-application-words-a-forms-413` also modifies; the
  statement that `ProblemText` also words `UploadFailed` while a page renders
  lives in `direct-uploads` "A page words a direct form as that form".

## Impact

Specification only: no code, no docs are changed here. Behaviour changes
against the specs of `main`: a hook past its limit no longer fails
`Failed()` `timeout` with an event; a hook's redirect is read as an answer
(`redirect refused`); a ten-member marker or descriptor is no longer malformed.
