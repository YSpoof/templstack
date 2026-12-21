## ADDED Requirements

### Requirement: The application words a form's problems
Every field error the framework itself writes for a form because a value did
not decode SHALL be a `ui.Problem` with an English default, the text of its
`String()`: `ui.NotWholeNumber` (`is not a whole number`), `ui.NotNumber` (`is
not a number`) and `ui.NotYesNo` (`is not yes or no`) for values that do not
parse, and `ui.UploadNeedsScript`, `ui.UploadExpired`, `ui.UploadFailed` and
`ui.UploadTooLarge` for stored file fields (capability `direct-uploads`,
requirement "The application words the problems of stored files"). A row's
field SHALL be worded under its full path (`Items.1.Quantity`), and a `*bool`,
`*int` or `*float64` field SHALL get the problem of its element.
`ui.ProblemText(fn func(cx *ui.Cx, field string, p ui.Problem) string)` SHALL set
ONE function for the whole process that words a problem for the request: `field`
is the path and `cx` is the one the form's function would get, so
`ui.FormName(cx.Request())` tells the form. The text SHALL be chosen on the
server, before the answer is written, and the 422 JSON of the runtime, the 422
page's `f.Error` and `uitest`'s `FormErrors()` SHALL carry the final text.
`""` from `fn` SHALL leave the English default for that field, and
`ui.ProblemText(nil)` SHALL restore every default. A field error the
application wrote with `ui.Invalid` SHALL never reach `fn`. A panic in `fn`
SHALL be recovered: the English text is used for that field and the failure is
reported to `OnError`, a `Failure` of kind `form` with the form's name, the
panic and its stack, and the status of the answer. The `Failed()` reasons are
codes, not sentences, and SHALL stay as they are.

#### Scenario: English without a function
- **WHEN** no function is set and a submission sends `Agree=maybe` for a `bool`
- **THEN** each problem's `String()` is its English text and the 422 holds `is not yes or no` for `Agree`, whatever the request's cookies (`ui` `TestProblemDefaults`)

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

#### Scenario: Empty text is the default, nil restores
- **WHEN** a function answers Portuguese for `N` and `""` for `Skip`, both sent as `x`, and later `ui.ProblemText(nil)` runs
- **THEN** the errors are `N`: Portuguese, `Skip`: `is not a whole number`; after `nil` every problem is English again (`ui` `TestProblemTextEmptyIsDefault`, `TestProblemTextWordsDecoding`)

#### Scenario: A panic in the function
- **WHEN** the function panics and a submission sends `Yes=maybe&Agree=maybe`
- **THEN** the answer is the 422 with `is not yes or no` for both fields, and `OnError` was told two failures of kind `form`, name `uiFormServe.yesNo` and status 422, each with the panic `no words` and a stack (`ui` `TestProblemTextPanicDecoding`)

#### Scenario: The test client shows the text
- **WHEN** `uitest` submits `Age=abc` in place and as a document to a form whose function words `NotWholeNumber`
- **THEN** `FormErrors()["Age"]` is the worded text and the page rendered again after the 422 contains it (`ui/uitest` `TestFormErrorsWordedProblems`)

#### Scenario: The exported names
- **WHEN** the exported names of package `ui` are listed
- **THEN** `Problem` and `ProblemText` are among them (`ui` `TestExportedNames`)
