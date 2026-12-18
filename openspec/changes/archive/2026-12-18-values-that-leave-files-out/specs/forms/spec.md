## MODIFIED Requirements

### Requirement: The outcome of a failed submission in the page's table
While the browser renders views, the page of a failed submission SHALL carry
member `o`, `[NAME, KEY, TEXTS, INPUT]`: the texts sent for the fields the
form declares (a field or row that is not declared, and a row beyond the ones
the input holds, left out), as the controls show them, and the input with the
sensitive fields blank; a stored file field and a file field SHALL be in
neither: the input SHALL travel without them, as every struct does
(`typed-values`), with its other fields. After `ui.Again` the texts SHALL be the input's values as `Format`
writes them. The sensitive fields' values SHALL appear nowhere in the page.
Under the default setting no page SHALL carry `o`.

#### Scenario: A failed submission
- **WHEN** `f` fails with `Title` `t<`, `Password` `hunter2`, `Count` `3x`, `Agree`, `Tags` and an item
- **THEN** the table holds the texts of `Title`, `Count`, `Agree`, `Tags` and `Items.0.Name`, the input with `Password` `""`, the reader reads it back, and `hunter2` appears nowhere; with the default, nothing

#### Scenario: Again
- **WHEN** the outcome has no texts, as after `ui.Again`
- **THEN** the texts are the input's values formatted

#### Scenario: A stored file
- **WHEN** the form has a stored file field and a file field, and fails with `Title` `t`
- **THEN** the texts and the input hold `Title` alone, the reference and the file name are in no text, and the input is not `null`: `"o":[["f","",{"Title":["t"]},{"Title":"t"}]]` (`internal/render` `TestOutcomeMemberLeavesStoredOut`; `browser/testdata/signaltable.json`, `failed submission of a form with a stored file field: the input without it`)

#### Scenario: A 422 page
- **WHEN** a sign-in form fails with the email `a@b` and the password `hunter2`, with the default and with views on
- **THEN** the first page holds no `"o":`; the second holds `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]` and no `hunter2`

