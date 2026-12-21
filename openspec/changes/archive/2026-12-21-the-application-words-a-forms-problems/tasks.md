# Tasks

## 1. Problems of decoding

- [x] 1.1 Each problem has an English default, and without a function the 422 holds it whatever the request (`ui` `TestProblemDefaults`)
- [x] 1.2 `ui.ProblemText` words a decoding problem for the request, in the 422 JSON and in the page rendered again, for a row's field under its full path and for a `*bool`, and the function is told the form, the field and the problem (`ui` `TestProblemTextWordsDecoding`)
- [x] 1.3 `""` leaves the field's default and `ui.ProblemText(nil)` restores every default (`ui` `TestProblemTextEmptyIsDefault`, `TestProblemTextWordsDecoding`)
- [x] 1.4 A text written with `ui.Invalid` never reaches the function (`ui` `TestProblemTextWordsDecoding`)
- [x] 1.5 A panic in the function is recovered, reported once per panic through `OnError` with the answer's status, and leaves the English text (`ui` `TestProblemTextPanicDecoding`)
- [x] 1.6 `uitest`'s `FormErrors()` and the page after the 422 carry the worded text (`ui/uitest` `TestFormErrorsWordedProblems`)
- [x] 1.7 `Problem` and `ProblemText` are exported (`ui` `TestExportedNames`)

## 2. Problems of stored files

- [x] 2.1 `UploadNeedsScript` and `UploadExpired` are worded for the form's submission (`ui` `TestProblemTextWordsUploads`)
- [x] 2.2 The begin answer carries the worded `UploadFailed` as `failed`, with the English text without a function (`ui` `TestProblemTextWordsUploads`)
- [x] 2.3 begin's 422 for a file of too many parts is worded (`ui` `TestProblemTextWordsTooLarge`)
- [x] 2.4 A panic in the function leaves begin's answers and aborts as they are without one, reported with the statuses 200 and 422 (`ui` `TestProblemTextPanicBegin`)
- [x] 2.5 The browser shows the text begin answered when a part fails for good and when sign answers 422 (`browser/test/form.direct.test.mjs`: `a failed file shows the text its begin answered`)
- [x] 2.6 The browser's constant is shown when begin answers no text and for begin's 400 (`browser/test/form.direct.test.mjs`: `a part that fails four times ends as the field's error and aborts`, `a begin 400 is the field's error`, `the limits and the message are the shared table's`)

## 3. Docs

- [x] 3.1 `docs/formfields.md` ("The application's words"), `docs/forms.md`, `docs/directuploads.md` and `docs/packages.md` say the same: no test, read against the code
