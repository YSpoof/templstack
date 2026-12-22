## MODIFIED Requirements

### Requirement: Begin
A begin request SHALL name a stored field of the form, a file name of 1 to
255 bytes of UTF-8 without `/` or NUL, a type of at most 255 bytes of
printable ASCII and a size from 0 to 2^53-1, else 400: a request no browser
sends for a real file. A file name a real file can have and the server does
not take (a control character: tab, line break, C1, DEL; more than 255 bytes;
a lone surrogate, which the request's JSON escapes) SHALL be refused as the
requirement "A file name the server does not take" says, before `Begin`.
`Begin` SHALL then run with them; an `Invalid` error SHALL be a 422 with the
field errors, `cx.Fail` its status, another error or a panic a 500, logged.
Its success SHALL answer a begun token, the part size and count, the URLs, the
header and the collected header's name.

#### Scenario: Begin succeeds
- **WHEN** the runtime begins `photo.jpg` of 20 MiB and `Begin` returns parts of 8 MiB with three URLs
- **THEN** the answer is 200 with a token, `partSize` 8388608, `parts` 3 and the three URLs

#### Scenario: Begin refuses the file
- **WHEN** `Begin` returns `ui.Invalid("Cover", "must be an image")`
- **THEN** the answer is 422 `{"errors":{"Cover":"must be an image"}}` and no byte is uploaded

#### Scenario: Field that is no stored field
- **WHEN** a begin request names `Title`, a text field
- **THEN** it is answered 400 and `Begin` does not run

#### Scenario: A request no browser sends
- **WHEN** a begin request has no name, a name with `/` or NUL, a name of invalid UTF-8, a field that is a text field or has a lone surrogate, a type that has a lone surrogate or is over 255 bytes, a negative size, no object, a member besides the four or bad syntax, also with a name a tab makes unfit
- **THEN** it is answered 400 and `Begin` does not run (`ui` `TestBeginWordsFileNames`, `TestDirectBegin`)

### Requirement: The application words the problems of stored files
The field errors of a stored file field SHALL be `ui.Problem`s worded by the
function of `ui.ProblemText` (capability `forms`, requirement "The application
words a form's problems"), each with an English default: `ui.UploadNeedsScript`
(`needs JavaScript to upload`) for a value that is no stored token,
`ui.UploadExpired` (`expired: choose the file again`) for an expired token,
`ui.UploadFailed` (`could not be uploaded`) for a file the browser could not
upload or whose name begin does not take, and `ui.UploadTooLarge` (`is too
large`) for a file that would take more parts than the limit. The first two
SHALL be worded where the submission is read, for the form's name, like any
problem of the submission. The begin answer SHALL carry the worded
`ui.UploadFailed`, for the field of the file and the request of begin, as the
member `failed`; the browser SHALL show that text as the field error when a
file fails after begin (a part that fails for good, a redirect, sign's 422) and
SHALL show its own constant `could not be uploaded` (`uploadFailed`) when the
answer holds none, and for begin's own 400, a request no browser sends for a
real file. begin's 422 for a file name the server does not take SHALL word
`ui.UploadFailed` the same way, and begin's 422 for a file of too many parts
SHALL word `ui.UploadTooLarge`, and the browser SHALL show each at the field. A
panic in the function SHALL leave the default text, the answer and the abort of
the upload as they are without a function, and SHALL be reported to `OnError`
as a `Failure` of kind `form` with the form's name and the status of the answer
(200 for begin's answer, 422 for its 422).

#### Scenario: A file name and an expired token
- **WHEN** a submission sends `Cover=photo.jpg`, and another sends a stored token that expired, both with `lang=pt` and a function that words Portuguese
- **THEN** each answer is 422 with the Portuguese text of `UploadNeedsScript` and of `UploadExpired` for `Cover` (`ui` `TestProblemTextWordsUploads`)

#### Scenario: Begin carries the text of a failed upload
- **WHEN** begin accepts a file with `lang=pt` and then without the cookie
- **THEN** the answer's `failed` is the Portuguese text of `UploadFailed` and then `could not be uploaded`, and the function was told the form `formsDirect` and the field `Cover` each time (`ui` `TestProblemTextWordsUploads`)

#### Scenario: A file over the part limit
- **WHEN** begin is asked for a file that would take more parts than the limit, with and without `lang=pt`
- **THEN** the answer is 422 with the Portuguese text, then `is too large`, for `Cover`, and the function was told the form `formsDirectNoSign` and `UploadTooLarge` each time (`ui` `TestProblemTextWordsTooLarge`)

#### Scenario: A file name the server does not take
- **WHEN** begin is asked for a file named with a tab, with a function that words Portuguese for the request, and again for a request it leaves alone
- **THEN** the answer is 422 with the Portuguese text of `UploadFailed` for the field, then `could not be uploaded` (`ui` `TestBeginWordsFileNames`)

#### Scenario: The browser shows the worded text
- **WHEN** a part fails for good after begin answered `failed` as `não pôde ser enviado`, and in another page sign answers 422
- **THEN** the field's error is that text, and `failed()` is empty (`browser/test/form.direct.test.mjs`: `a failed file shows the text its begin answered`)

#### Scenario: The browser's constant
- **WHEN** begin answers no `failed` and a part fails for good, or begin answers 400
- **THEN** the field's error is `could not be uploaded`, the constant the shared table of limits holds (`browser/test/form.direct.test.mjs`: `a part that fails four times ends as the field's error and aborts`, `a begin 400 is the field's error`, `the limits and the message are the shared table's`)

#### Scenario: A panic in begin
- **WHEN** the function panics while begin answers for a file of normal size and for one of too many parts
- **THEN** each answer and each abort are those given without a function, and `OnError` was told two failures of kind `form` and name `formsDirectNoSign`, with the statuses 200 and 422 (`ui` `TestProblemTextPanicBegin`)

## ADDED Requirements


### Requirement: A file name the server does not take
A begin request for a stored field of the form whose file name has a control
character (tab, line break, C1 control, DEL), is over 255 bytes, or has a lone
surrogate SHALL be answered 422 with the field error
`ui.UploadFailed` at that file's field, worded by `ui.ProblemText` for the
request (the English default `could not be uploaded` when none is set), before
`Begin` runs, and not logged. The browser SHALL show the text at the field,
upload nothing and leave the form usable.

#### Scenario: Names a real file can have
- **WHEN** begin is asked for files named with a tab, a line break, a C1 control, a DEL, 256 bytes or a lone surrogate, for `Cover` and for `Files`, with and without a function that words Portuguese for the request
- **THEN** each answer is 422 with the field error `UploadFailed` at that field, in Portuguese for the request the function words and `could not be uploaded` otherwise, and `Begin` does not run (`ui` `TestBeginWordsFileNames`)

#### Scenario: The browser shows it
- **WHEN** a visitor submits a form with a file named `a<tab>b.png` or `a<line break>b.png` and begin answers 422 with `{"errors":{"Files":"não pôde ser enviado"}}`
- **THEN** the runtime sent the name as the JSON escapes, sent only the begin request, and the form's answer is that error at `Files` (`browser/test/formDirectNames.test.mjs`: `a begin 422 for "a\tb.png" is the field's worded error`, `a begin 422 for "a\nb.png" is the field's worded error`)
