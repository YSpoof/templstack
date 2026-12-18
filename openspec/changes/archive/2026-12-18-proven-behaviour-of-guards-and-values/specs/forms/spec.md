## MODIFIED Requirements

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the input of a failed submission of `f` that the render shows, the one
`ui.Again` gave or else the decoded one, its file fields and sensitive
fields cleared, else `initial` whole, its file fields and sensitive fields
included. `f.Pending()` SHALL be false and
`f.Failed()` empty on the server. Outside a failed submission of `f` the
errors SHALL be empty.

#### Scenario: Edit form
- **WHEN** a page renders `{{ v := edit.Values(Profile{Name: user.Name}) }}` on a GET
- **THEN** `v.Name` is the user's name

#### Scenario: Values after failure
- **WHEN** the same page renders for a failed submission with `Name=Ann`
- **THEN** `v.Name` is `Ann`

#### Scenario: Another form on the page
- **WHEN** a page holds forms `a` and `b` and `a` failed
- **THEN** `b.Error("X")` is empty and `b.Values(init)` is `init`

#### Scenario: Rows after failure
- **WHEN** a page renders for a failed submission of three rows whose second has `Items.1.Description=Hose&Items.1.Quantity=abc`
- **THEN** `v.Items` holds three rows, the second with `Description` `Hose` and `Quantity` 0, and `f.Error("Items.1.Quantity")` is `is not a whole number`

#### Scenario: Values given by Again
- **WHEN** the function appends an empty row to two submitted rows and returns `ui.Again(in)`
- **THEN** `v.Items` holds three rows in the page rendered again

#### Scenario: File field in the input of Again
- **WHEN** a form with `Avatar *multipart.FileHeader` receives a file and its function returns `ui.Again(in)`
- **THEN** `f.Values(init).Avatar` is `nil` in the page rendered again

#### Scenario: The initial value is given whole
- **WHEN** a page of a form with a text field, a stored file field and a sensitive field renders `f.Values(initial)` with every field set, on a GET
- **THEN** the page shows the text, the stored file's reference and name, and the sensitive field as set in the initial value (`ui` `TestFormValuesOfAFormWithFilesAndSecrets`)

#### Scenario: The shown fields after a refusal
- **WHEN** a submission with `Title` `invalid` (`ui.Invalid`) or `again` (`ui.Again`), a sensitive `Pass` `hunter2` and a stored file token is refused, and the page renders again
- **THEN** the answer is 422 and `f.Values(initial)` gives the `Title` sent, with the stored file and the sensitive field zero, though the function got all three (`ui` `TestFormValuesOfAFormWithFilesAndSecrets`)

### Requirement: Only an executable script in templ.Raw is reported
The development check of the text `templ.Raw` writes in the browser SHALL
report a script element only when the HTML parser would run it, and SHALL
NOT report a data block: a script whose first `type` attribute, stripped of
ASCII white space and compared without case, is `application/ld+json` or
`application/json`. Every other script SHALL be reported: no `type`, an empty
one, `module`, `text/javascript`, `text/plain`, a type with a suffix or with a
character other than ASCII white space around it (a vertical tab, a no-break
space), a type written with a character reference, a `data-type` attribute, a
data block that is not the first `type`, and a tag that does not end. Text
that holds a data block followed by an executable script SHALL be
reported, also when the data block's own text holds `</script><script>`.
Nothing SHALL be reported in production, and the markup SHALL be written as it is.

#### Scenario: A data block is written and not reported
- **WHEN** `templ.Raw` writes `<script type="application/ld+json">{"name":"</script>"}</script>` in development
- **THEN** the text is written as it is and nothing is reported (`browser` `formRender.test.mjs`: `templ.Raw goes in unescaped; a script element is reported once in development`)

#### Scenario: What is executable and what is inert
- **WHEN** `executableScript` reads the sixteen texts of executable scripts (among them `<script>x()</script>`, `<script type="module">`, `<script type="\vapplication/json">`, a no-break space after the type, `application/&#106;son`, a data block followed by `<script>x()</script>`) and the thirteen of data blocks (among them `<SCRIPT TYPE=" Application/LD+JSON\n\t">`, single-quoted and unquoted types, `<script/type="application/json" id="d">`, an unterminated data block, a data block holding `<script>`)
- **THEN** it is true for each of the first and false for each of the second (`browser` `formRender.test.mjs`: `an executable script element is one whose type is no data block's, as the HTML parser decides`)

#### Scenario: Data blocks beside scripts
- **WHEN** `executableScript` reads a script before or after a data block, two data blocks of either type, and data blocks holding text that looks like a script
- **THEN** a script before a data block, after one, and after a data block and a paragraph is reported; two data blocks, of `application/json` and `application/ld+json`, are not; text that looks like a script in a data block's string is not reported where the block does not end in it (a JSON-escaped `\u003cscript\u003e`, `<\/script>`, an opening tag never closed, `<script type=module>x()`) (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: A data block ends at the first closing tag
- **WHEN** a data block's string holds an unescaped `</script`, in any letter case, followed by `<script>x()</script>`, or by `<img src=x onerror=y()>`, or by nothing
- **THEN** the block ends there and what follows is read again: the `<script>` that follows is reported, the `<img>` (not a script element) and nothing are not (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: A data block that does not end
- **WHEN** a data block is not closed and nothing follows it
- **THEN** it is not reported (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: The check over-reports and never under-reports
- **WHEN** the text holds `<!--<script>` in a data block followed by `</script><script>x()</script>`, a `</scripty` inside a data block's string followed by a script, or a script inside an HTML comment
- **THEN** each is reported though a browser would not run it, which is the safe side: the check reports a script the browser would not run, never the reverse (`browser` `formRender.dataBlocks.test.mjs`)
