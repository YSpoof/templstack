## MODIFIED Requirements

### Requirement: The frame leaves out the address in a form's action
The frame digest SHALL leave out the value of the `action` attribute that
`f.Attrs()` writes for a form without `ui.Action`, which holds the request's
path and query, or on an address too long for a submission `_long=1` in their
place (forms, "A form on an address too long for a submission"), and the
form's name and key alone, on a page that names its visitor and on one that
does not. That the form has the attribute, its other attributes, its fields,
its content, its name and its key SHALL count. An `action` written any other
way SHALL count as it is.

#### Scenario: Two addresses share the frame
- **WHEN** a layout holds such a form (one form, an instance, one form twice, two forms, a form in a block, or a form with `ui.Action`) and the page is rendered at `/x`, `/y/z`, `/x?q=a&b=%22`, `/x?_form=old` and `//x`, with and without a named visitor
- **THEN** the frame digests are equal (`ui` `TestFrameDigestLeavesAFormsAddressOut`)

#### Scenario: The rest of the form counts
- **WHEN** two renders at one address differ in the form's name, key, method, a field's name, a hidden value, having an `action`, or in the form having `ui.Action`
- **THEN** their frame digests differ, with and without a named visitor (`ui` `TestFrameDigestCountsTheRestOfAForm`)

#### Scenario: An action written by hand
- **WHEN** a layout writes by hand a form beside a `ui.Form`, and two renders differ only in the hand-written `action`
- **THEN** their frame digests differ (`ui` `TestFrameDigestCountsAWrittenAction`)

#### Scenario: A layout with a form stays
- **WHEN** headless Chrome goes, under a layout that holds forms without `ui.Action` and a counter raised to 1, to another path, to another query, back and forward, by the server's render and by the page's view, under each driver
- **THEN** each swap replaces the page region alone and the counter is still 1 (`internal/browsercases` `TestLayoutFormFollowsTheAddress`: `apiServer`, `apiView`, `historyServer`, `historyView`)
