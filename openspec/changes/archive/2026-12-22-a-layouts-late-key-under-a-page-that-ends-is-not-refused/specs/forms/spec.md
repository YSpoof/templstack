## MODIFIED Requirements

### Requirement: The application words a form's problems
Every field error the framework itself writes for a form because a value did
not decode SHALL be a `ui.Problem` with an English default, the text of its
`String()`: `ui.NotWholeNumber` (`is not a whole number`), `ui.NotNumber` (`is
not a number`) and `ui.NotYesNo` (`is not yes or no`) for values that do not
parse, and `ui.UploadNeedsScript`, `ui.UploadExpired`, `ui.UploadFailed` and
`ui.UploadTooLarge` for stored file fields (capability `direct-uploads`,
requirement "The application words the problems of stored files"), and
`ui.FormTooLarge` (`413 request body too large`) for a whole submission over
its form's limits, the body's size or the count of fields, which is no field's
error. A row's
field SHALL be worded under its full path (`Items.1.Quantity`), and a `*bool`,
`*int` or `*float64` field SHALL get the problem of its element.
`ui.ProblemText(fn func(cx *ui.Cx, field string, p ui.Problem) string)` SHALL set
ONE function for the whole process that words a problem for the request: `field`
is the path and `cx` is the one the form's function would get, so
`ui.FormName(cx.Request())` tells the form. The text SHALL be chosen on the
server, before the answer is written, and the 422 JSON of the runtime, the 422
page's `f.Error` and `uitest`'s `FormErrors()` SHALL carry the final text.
`""` from `fn` SHALL leave the English default for that field, and
`ui.ProblemText(nil)` SHALL restore every default. A form submission over its
form's limits SHALL be answered 413, `Cache-Control: no-store` and
`Content-Type: text/plain; charset=utf-8`, with the text `fn` returns for
`ui.FormTooLarge` and the field `""`, a document submission and one in place
alike, and the function SHALL not run; the text SHALL be written as plain text,
never as HTML. Without that text (no function set, `""` returned, or a panic of
`fn`) the body SHALL be exactly `413 request body too large` and a line feed,
as before this problem existed. The page in place SHALL keep reporting a
server's 413 as `Failed()` `status 413` and the runtime's own size check as
`too large`; the 413 of procedures, resources, shards and the direct-upload
hooks SHALL not be worded. A field error the
application wrote with `ui.Invalid` SHALL never reach `fn`. A panic in `fn`
SHALL be recovered: the English text is used for that field and the failure is
reported to `OnError`, a `Failure` of kind `form` with the form's name, the
panic and its stack, and the status of the answer, or status 0 where the
function words a direct form's stored field while a page renders (capability
`direct-uploads`, requirement "A page words a direct form as that form"), which
no answer carries. The `Failed()` reasons are
codes, not sentences, and SHALL stay as they are.

#### Scenario: English without a function
- **WHEN** no function is set and a submission sends `Agree=maybe` for a `bool`
- **THEN** each problem's `String()` is its English text, `FormTooLarge`'s being `413 request body too large`, and the 422 holds `is not yes or no` for `Agree`, whatever the request's cookies (`ui` `TestProblemDefaults`)

#### Scenario: A function words a problem for the request
- **WHEN** a function answers Portuguese for a request with the cookie `lang=pt` and `""` otherwise, and `Agree=maybe` is submitted with and without the cookie
- **THEN** the 422 holds the Portuguese text for the first and `is not yes or no` for the second, and the function was told the form `uiFormServe.yesNo`, the field `Agree` and `NotYesNo` each time (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: The page rendered again shows the text
- **WHEN** a document submission sends `Yes=maybe` and the request carries `lang=pt`
- **THEN** the answer is 422 and the page's `f.Error` for the field is the Portuguese text (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: A row's field and a pointer
- **WHEN** a row form is submitted with `Items.1.Quantity=abc`, and another form with `P=maybe` for a `*bool`
- **THEN** the function is called once with the field `Items.1.Quantity` and `NotWholeNumber`, the row shows the Portuguese text, and the `*bool` field `P` is worded as `NotYesNo` (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: An application's error never reaches the function
- **WHEN** the form's function fails a row with `ui.Invalid` (`must be positive`)
- **THEN** the page shows `must be positive` and the function was not called (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: A submission over the limits is worded
- **WHEN** a function answers Portuguese for a request with the cookie `lang=pt` and `""` otherwise, and the edit form receives a body of 1 MiB and more of `Email` and, in another submission, 1001 fields, each as a document submission and in place, with and without the cookie
- **THEN** each answer is 413 with `Cache-Control: no-store` and `Content-Type: text/plain; charset=utf-8`, with the Portuguese text and a line feed for the requests with the cookie and `413 request body too large` and a line feed for the others, the form's function does not run, and the function was told the form `uiFormServe.edit`, the field `""` and `FormTooLarge` for each of the eight requests that reached it (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: Without a function the line is the same as before
- **WHEN** no function is set and a body over the limits is submitted, in place and as a document
- **THEN** the answer is 413 with exactly `413 request body too large` and a line feed, the plain text type and `no-store`, and the form's function does not run (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: A multipart submission that is too large
- **WHEN** a form with a file field is posted as multipart with a body above its upload limit, with more than 1000 parts, with text values above 1 MiB together, and with one text value above what the parser keeps in memory, as a document and in place, with `ui.ProblemText` set and without
- **THEN** each answers 413, `text/plain; charset=utf-8`, `no-store`, with the application's text for `FormTooLarge` and the field `""` when set and `413 request body too large` and a line feed without, and the form's function does not run (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: The text is plain text
- **WHEN** the function answers `<b>grande</b>` for `FormTooLarge`
- **THEN** the 413 body is `<b>grande</b>` and a line feed, with `Content-Type: text/plain; charset=utf-8` (`ui` `TestProblemTextFormTooLargePlain`)

#### Scenario: A panic of the function leaves the line
- **WHEN** the function panics and a body of more than 1000 fields is submitted
- **THEN** the answer is the 413 with exactly `413 request body too large` and a line feed, and `OnError` was told one failure of kind `form`, name `uiFormServe.edit` and status 413, with the panic `no words` and a stack (`ui` `TestProblemTextPanicFormTooLarge`)

#### Scenario: Empty text is the default, nil restores
- **WHEN** a function answers Portuguese for `N` and `""` for `Skip`, both sent as `x`, and later `ui.ProblemText(nil)` runs
- **THEN** the errors are `N`: Portuguese, `Skip`: `is not a whole number`; after `nil` every problem is English again (`ui` `TestProblemTextEmptyIsDefault`, `TestProblemTextWordsDecoding`)

#### Scenario: A panic while a page words a direct form
- **WHEN** the function panics while a page that places a direct form renders
- **THEN** the page renders without words for that form, and `OnError` was told one failure of kind `form` for each stored field worded, with the worded form's name and status 0 (`ui` `TestUploadTextsPanicIsTheWordedForms`)

#### Scenario: A panic in the function
- **WHEN** the function panics and a submission sends `Yes=maybe&Agree=maybe`
- **THEN** the answer is the 422 with `is not yes or no` for both fields, and `OnError` was told two failures of kind `form`, name `uiFormServe.yesNo` and status 422, each with the panic `no words` and a stack (`ui` `TestProblemTextPanicDecoding`)

#### Scenario: The test client shows the text
- **WHEN** `uitest` submits `Age=abc` in place and as a document to a form whose function words `NotWholeNumber`
- **THEN** `FormErrors()["Age"]` is the worded text and the page rendered again after the 422 contains it (`ui/uitest` `TestFormErrorsWordedProblems`)

#### Scenario: The exported names
- **WHEN** the exported names of package `ui` are listed
- **THEN** `Problem`, `ProblemText` and `FormTooLarge` are among them (`ui` `TestExportedNames`)

#### Scenario: A server's 413 in place fails the form
- **WHEN** an enhanced submission is answered 413, with a plain-text body (the application's own words) or with a JSON body shaped like `{"errors":{"Email":"x"}}`, on a page whose `Email` shows the error `kept`
- **THEN** the body is neither read as errors nor shown: `Failed()` is `status 413`, `Pending()` is false, the form's errors are as they were (`Email` still `kept`), and one `templstack:error` with detail `{ kind: "form", name: "signup", status: 413, reason: "status 413" }` reaches a listener on `document` (`browser/test/form.test.mjs`: `a submission answered 413 fails with status 413 and its body is neither read as errors nor shown`)
