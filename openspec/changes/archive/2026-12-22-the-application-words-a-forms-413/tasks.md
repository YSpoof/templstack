# Tasks

## 1. The form's 413

- [x] 1.1 A body over 1 MiB and a body of more than 1000 fields are answered 413, `no-store`, plain text, with the text of the function for `FormTooLarge` and the field `""`, for a document submission and one in place, and the function is told the form, `""` and the problem (`ui` `TestProblemTextWordsFormTooLarge`)
- [x] 1.2 Without a function, or for `""` from it, the body is `413 request body too large` and a line feed and the form's function does not run (`ui` `TestProblemTextWordsFormTooLarge`)
- [x] 1.3 The text is written as plain text, never HTML (`ui` `TestProblemTextFormTooLargePlain`)
- [x] 1.4 A panic of the function is reported once through `OnError` with status 413 and leaves the English line (`ui` `TestProblemTextPanicFormTooLarge`)
- [x] 1.5 `FormTooLarge` has its English text and is exported (`ui` `TestProblemDefaults`, `TestExportedNames`)
- [x] 1.6 A multipart submission that is too large in each of its four ways is worded alike (`ui` `TestProblemTextWordsFormTooLarge`)

## 2. Docs

- [x] 2.1 `docs/formfields.md` ("The application's words"), `docs/forms.md`, `docs/formsbrowser.md` and `docs/packages.md` say the same: no test, read against the code
