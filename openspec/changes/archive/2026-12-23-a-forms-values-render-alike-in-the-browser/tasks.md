## 1. Server

- [x] 1.1 A 422 in place carries member `o` when asked, `errors` alone otherwise; names that are no field are left aside (`ui` `TestFormValuesTable`, `TestFormValuesAsked`; `browser/testdata/formvalues.json`)
- [x] 1.2 A 422 page's table carries `o` where the browser may render it, with the default too, and never without a failure (`ui` `TestReadsOutcome`, `TestOutcomeInTheDefaultSetup`; `internal/render` `TestOutcomeMemberWhereItIsRead`)

## 2. Browser

- [x] 2.1 The header, sent only with `formRender.js`, naming the password controls (`browser/test/form.values.test.mjs`)
- [x] 2.2 The failed submission follows each answer; states after a failure; a malformed `o`; the kept-values limit (`browser/test/form.values.test.mjs`)
- [x] 2.3 Password inputs added after the bind are withheld and emptied (`browser/test/form.passwords.test.mjs`)
- [x] 2.4 Server and browser render a failed submission alike in three setups (`internal/coherence/pages` `TestFailedValues`, `TestPagesCoherence`)

## 3. Passwords written by hand

- [x] 3.1 Constant names registered as sensitive (`internal/templgen` `TestLiteralPasswords`)
- [x] 3.2 Unreadable name or type: values withheld, with a note (`TestLiteralPasswords`; `ui` `TestWithheldValues`; `cmd/templstack` `TestWithheldValuesNote`)
- [x] 3.3 The rendered page is scanned (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`; `ui` `TestPasswordFoundAfterField`)

## 4. Second fix round

- [x] 4.1 A password input's name stays a password's for the page, in every row (`browser/test/form.passwords.test.mjs`)
- [x] 4.2 The scan withholds by the form the input stands in (`internal/render` `TestPasswordInputsByForm`; `ui` `TestPasswordInputOfAnotherForm`, `TestPasswordFoundAfterField`)
- [x] 4.3 Development logs a value that travels without a control (`ui` `TestUnshownFieldsLogged`; `internal/render` `TestUnshownFields`)
- [x] 4.4 A hand-written password of an input type that cannot be named gives a note and stops no block (`internal/templgen` `TestLiteralPasswords`, `TestLiteralPasswordOfUnnamedTypeBuilds`)
- [x] 4.5 A derived value that reads a form's values puts `o` on the 422 page (`internal/coherence/pages` `TestDerivedValues`)
- [x] 4.6 A submission over the limits gives nothing back (`ui` `TestFormValuesAsked`)
