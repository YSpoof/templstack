## 1. The scan on a page whose forms are in doubt

- [x] 1.1 A form's tags, HTML, templates, CDATA and raw text in svg, math and select; forms nested or left open; noscript without scripting; cut tags; script comments; declarations (`internal/render` `TestPasswordInputsOfMisreadForms`)
- [x] 1.2 What a browser places alike stays per form (`internal/render` `TestPasswordInputsOfReadForms`, `TestPasswordInputsByForm`)
- [x] 1.3 A tag ends as the HTML parser ends it (`internal/render` `TestTagEnd`)
- [x] 1.4 Inputs of hand-written components (`ui` `TestPasswordInputsOfHandWrittenComponents`)
- [x] 1.5 Forms in tables, elements closed out of order, formatting elements, the depth of open elements, doubts after the input (`internal/render` `TestPasswordInputsByForm`, `TestPasswordInputsOfMisreadForms`, `TestPasswordInputsOfReadForms`)
- [x] 1.6 Names and attributes cut as a browser cuts them (`internal/render` `TestAttributes`, `TestTagName`, `TestPlaceTable`; `ui` `TestScanTag`, `TestHeadDigestTable`)
- [x] 1.7 Time linear in the page (`internal/render` `TestPasswordScanManyRawTexts`)
- [x] 1.8 Each condition of the order of elements alone, and the elements that leave a marker (`internal/render` `TestPasswordNestingInDoubt`, `TestPasswordInputsAfterMarkers`, `TestOpenElements`)
- [x] 1.9 A page deeper than the scan reads carries no outcome (`internal/render` `TestPasswordInputsDeeperThanRead`)
- [x] 1.10 Comments and raw text in the head (`ui` `TestHeadDigestTable`, `TestPageHeadRefused`)

## 2. The warning of an Again alone

- [x] 2.1 Once per form in development, none in production (`ui` `TestFormRowsRuntimeWarnsOnce`, `TestFormRowsRuntime`)

## 3. Behaviour specified after the fact

- [x] 3.1 The time limit and a direct upload hook's 422 (`browser/test/form.values.test.mjs`: `a submission past the time limit keeps the values of the 422 before it`, `a direct upload hook's 422 gives f.Values the initial values again`)
- [x] 3.2 A local that holds `f.Values` (`internal/templgen` `TestValuesHeldInALocal`)
- [x] 3.3 A late `gen.WithholdValues` and the notes of `templstack dev` (`ui` `TestWithholdValuesAfterStart`; `cmd/templstack` `TestWithheldValuesNoteOncePerDevRerun`)
- [x] 3.4 An input that cannot be encoded (`ui` `TestFormValuesUnencodableInput`)
- [x] 3.5 A field no control shows after `Again` (`ui` `TestAgainFieldWithoutAControlTravels`)
