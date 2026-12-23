## 1. Render

- [x] 1.1 A derived value's captures carry a form or an instance as a marker's do, with the errors shown, through a second derived value too (`rx/ref` `TestDerivedFormCapture`)
- [x] 1.2 A block's derived values over a form and an instance, fresh and after either failed, render alike in the browser (`internal/coherence/blocks` `TestDerivedFormsCoherence`)
- [x] 1.3 A page view with such derived values, fresh and after either failed (`/derivedforms`: `internal/coherence/pages` `TestPagesCoherence`)

## 2. Browser

- [x] 2.1 A derived value follows errors, pending, failed and the clearing on edit, with and without a key, inline and from the table (`browser/test/form.derived.test.mjs`: `a derived value follows the form's state (key "...", ...)`)
- [x] 2.2 A derived value over `Values` reads the input the table carries (`a derived value over Values reads the submission the page shows`)

## 3. Frame digest

- [x] 3.1 The submitted value counts through a derived value, and a form without an outcome does not (`ui` `TestFrameDigestCountsAFormsValues`)
- [x] 3.2 A converted form capture, with and without errors, counts for its instance's outcome only (`internal/render` `TestFollowedForm`)
