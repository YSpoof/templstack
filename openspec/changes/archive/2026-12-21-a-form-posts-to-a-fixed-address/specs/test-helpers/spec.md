## MODIFIED Requirements

### Requirement: Submitting a form
`Submit(page, form, values, options...)` SHALL post `values` to the URL the
form declared as `form` posts to from `page`, as a browser without
JavaScript does, and with `InPlace()` as the runtime does: for a form
declared with `ui.Action` that URL is its action, whatever `page` is, with
`_form` and `_key` appended as the browser writes them. Field names are
those of the form, rows included (`Items.0.Description`).

#### Scenario: Success without JavaScript
- **WHEN** a test submits valid values to the sign-up form
- **THEN** the answer is 303 and `Redirect()` returns the destination

#### Scenario: Failure without JavaScript
- **WHEN** a test submits an age of `12`
- **THEN** the answer is 422 and `Clean()` shows the page with the error next to the field

#### Scenario: Rows
- **WHEN** a test submits `Items.0.Description=Pump` and `Items.1.Description=Hose`
- **THEN** the form's function receives two rows

#### Scenario: A form with an action
- **WHEN** the target of the form declared with `ui.Action("/?save")` is asked for from `/other?x=1` and from `/missing`, for its instance `k 1`, and of the form declared with `ui.Action("/")` from `/a`
- **THEN** the targets are `/?save&_form=uiAction.save`, `/?save&_form=uiAction.save&_key=k+1` and `/?_form=uiAction.direct`, the URLs `Submit` posts to (`ui` `TestActionFormTarget`)
