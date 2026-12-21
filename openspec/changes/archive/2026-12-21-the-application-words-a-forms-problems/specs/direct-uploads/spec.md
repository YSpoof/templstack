## ADDED Requirements

### Requirement: The application words the problems of stored files
The field errors of a stored file field SHALL be `ui.Problem`s worded by the
function of `ui.ProblemText` (capability `forms`, requirement "The application
words a form's problems"), each with an English default: `ui.UploadNeedsScript`
(`needs JavaScript to upload`) for a value that is no stored token,
`ui.UploadExpired` (`expired: choose the file again`) for an expired token,
`ui.UploadFailed` (`could not be uploaded`) for a file the browser could not
upload, and `ui.UploadTooLarge` (`is too large`) for a file that would take more
parts than the limit. The first two SHALL be worded where the submission is
read, for the form's name, like any problem of the submission. The begin
answer SHALL carry the worded `ui.UploadFailed`, for the field of the file and
the request of begin, as the member `failed`; the browser SHALL show that text
as the field error when a file fails after begin (a part that fails for good,
a redirect, sign's 422) and SHALL show its own constant `could not be uploaded`
(`uploadFailed`) when the answer holds none, and for begin's own 400. begin's
422 for a file of too many parts SHALL word `ui.UploadTooLarge` the same way,
and the browser SHALL show it at the field. A panic in the function SHALL leave
the default text, the answer and the abort of the upload as they are without a
function, and SHALL be reported to `OnError` as a `Failure` of kind `form`
with the form's name and the status of the answer (200 for begin's answer, 422
for its 422).

#### Scenario: A file name and an expired token
- **WHEN** a submission sends `Cover=photo.jpg`, and another sends a stored token that expired, both with `lang=pt` and a function that words Portuguese
- **THEN** each answer is 422 with the Portuguese text of `UploadNeedsScript` and of `UploadExpired` for `Cover` (`ui` `TestProblemTextWordsUploads`)

#### Scenario: Begin carries the text of a failed upload
- **WHEN** begin accepts a file with `lang=pt` and then without the cookie
- **THEN** the answer's `failed` is the Portuguese text of `UploadFailed` and then `could not be uploaded`, and the function was told the form `formsDirect` and the field `Cover` each time (`ui` `TestProblemTextWordsUploads`)

#### Scenario: A file over the part limit
- **WHEN** begin is asked for a file that would take more parts than the limit, with and without `lang=pt`
- **THEN** the answer is 422 with the Portuguese text, then `is too large`, for `Cover`, and the function was told the form `formsDirectNoSign` and `UploadTooLarge` each time (`ui` `TestProblemTextWordsTooLarge`)

#### Scenario: The browser shows the worded text
- **WHEN** a part fails for good after begin answered `failed` as `não pôde ser enviado`, and in another page sign answers 422
- **THEN** the field's error is that text, and `failed()` is empty (`browser/test/form.direct.test.mjs`: `a failed file shows the text its begin answered`)

#### Scenario: The browser's constant
- **WHEN** begin answers no `failed` and a part fails for good, or begin answers 400
- **THEN** the field's error is `could not be uploaded`, the constant the shared table of limits holds (`browser/test/form.direct.test.mjs`: `a part that fails four times ends as the field's error and aborts`, `a begin 400 is the field's error`, `the limits and the message are the shared table's`)

#### Scenario: A panic in begin
- **WHEN** the function panics while begin answers for a file of normal size and for one of too many parts
- **THEN** each answer and each abort are those given without a function, and `OnError` was told two failures of kind `form` and name `formsDirectNoSign`, with the statuses 200 and 422 (`ui` `TestProblemTextPanicBegin`)
