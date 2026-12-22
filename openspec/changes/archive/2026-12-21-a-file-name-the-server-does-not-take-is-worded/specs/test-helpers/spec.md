## MODIFIED Requirements

### Requirement: Stored files in a submission
`uitest.Stored(field, ref, name, typ, size)` SHALL send a stored token for
the field sealed as the framework seals one, so a test reaches the form's
function without a store. `uitest.StoredExpired(field, ref, name, typ, size)`
SHALL send one whose life has ended: the submission SHALL be answered with the
field error `ui.UploadExpired`, worded by `ui.ProblemText`, and the form's
function SHALL NOT run. `uitest.StoredAsText(field, text)` SHALL send `text` as
the field's value, as a browser without JavaScript sends the chosen file's
name: the submission SHALL be answered with the field error
`ui.UploadNeedsScript`, worded by `ui.ProblemText`, and the function SHALL NOT
run. A field that is no stored file field of the form SHALL fail the test,
naming the option and the field. A stored field without any of these options
and without `uitest.Direct` SHALL NOT be sent.

#### Scenario: The function alone
- **WHEN** a test submits with `uitest.Stored("Cover", "asset-1", "a.png", "image/png", 3)`
- **THEN** the function receives `Cover` with those values and no hook runs

#### Scenario: A token that expired
- **WHEN** a test submits in place with `uitest.StoredExpired("Cover", "asset-1", "a.png", "image/png", 3)`, then for an instance with a fresh `uitest.Stored` for `Cover` and an expired one for `Files`, then as a document, with a function that words `UploadExpired`
- **THEN** each answer is 422, its `FormErrors` hold only the expired field's text (`Cover`, `Files`, and for the document the function was told `Cover` and `UploadExpired`), and the form's function did not run (`ui/uitest` `TestStoredExpired`)

#### Scenario: A file name where a token belongs
- **WHEN** a test submits with `uitest.StoredAsText("Cover", "photo.jpg")` in place, with two of `Files`, and as a document, with a function that words `UploadNeedsScript`
- **THEN** each answer is 422 with `FormErrors` of that field's worded text, the document's function was told `Cover` and `UploadNeedsScript`, and the form's function did not run (`ui/uitest` `TestStoredAsText`)

#### Scenario: A field that is no stored field
- **WHEN** a test gives `uitest.StoredExpired` or `uitest.StoredAsText` for `Title`, a text field
- **THEN** the test fails with `"Title" is no stored file field of form fixture.direct`, naming the option (`ui/uitest` `TestStoredExpired`, `TestStoredAsText`)
