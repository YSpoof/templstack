# Tasks

## 1. Begin refuses a name the server does not take

- [x] 1.1 A tab, a line break, a C1 control, a DEL, a name of 256 bytes and a lone surrogate, in `Cover` and in `Files`, are 422 with the field error `UploadFailed` at that field, the default English text without a function and the function's text for the request with one, and `Begin` does not run (`ui` `TestBeginWordsFileNames`)
- [x] 1.2 A request no browser sends for a real file stays 400, also when it holds a name of 1.1: no name, a slash, a NUL, raw invalid UTF-8, a text field, a surrogate in the field or the type, a long type, a negative size, no object, an unknown member, bad syntax; `Begin` does not run (`ui` `TestBeginWordsFileNames`, `TestDirectBegin`)
- [x] 1.3 The browser ends the uploads with begin's 422 text as the field's error, after one begin request and no other, for a name with a tab and one with a line break (`browser/test/formDirectNames.test.mjs`: `a begin 422 for "a\tb.png" is the field's worded error`, `a begin 422 for "a\nb.png" is the field's worded error`)

## 2. The test helpers

- [x] 2.1 `uitest.StoredExpired` gives the field error `UploadExpired` worded by `ProblemText`, in place and as a document, the function not run, beside a fresh `Stored`, for an instance; a field that is no stored file field fails the test (`ui/uitest` `TestStoredExpired`)
- [x] 2.2 `uitest.StoredAsText` gives the field error `UploadNeedsScript` worded by `ProblemText`, in place, as a document and for several files of one field, the function not run; a field that is no stored file field fails the test (`ui/uitest` `TestStoredAsText`)

## 3. Docs

- [x] 3.1 `docs/directuploads.md`, `docs/formfields.md`, `docs/testing.md` and `docs/packages.md` say the same: no test, read against the code
