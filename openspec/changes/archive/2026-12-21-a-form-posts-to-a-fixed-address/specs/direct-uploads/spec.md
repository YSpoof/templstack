## MODIFIED Requirements

### Requirement: Hook requests are form requests
The hooks SHALL be served at the form's own address with
`_upload=begin|sign|complete|abort` added to the query, as a POST: the
checks of a submission (cross-site and cross-origin 403, another build 412,
an unknown form 404, a bad key 400), then the page's middleware and the
page function, which SHALL name a page (404). A `_upload` given twice or
with another value SHALL be 400; a form without `Direct` 404. For a form declared with `ui.Action` the hooks SHALL be served at its action, with `_upload` added to its query, and at no other path (requirement "A form with an action is served at its address alone" of `forms`).

#### Scenario: Cross-site hook
- **WHEN** a hook request carries `Sec-Fetch-Site: cross-site`
- **THEN** it is answered 403 and no hook runs

#### Scenario: Refused by middleware
- **WHEN** the page's middleware answers a hook request itself
- **THEN** no hook runs

#### Scenario: Page that names no page
- **WHEN** a hook request goes to a path whose page function returns no page
- **THEN** it is answered 404 and no hook runs

#### Scenario: Unknown word
- **WHEN** a request has `_upload=start`, or `_upload` twice
- **THEN** it is answered 400

#### Scenario: Form without the option
- **WHEN** a request has `_upload=begin` for a form without `Direct`
- **THEN** it is answered 404

#### Scenario: A form with an action
- **WHEN** the `begin` hook of a form declared with `ui.Action("/")` is posted at `/other` and at `/`
- **THEN** at `/other` it answers as the hook of a form name nothing declares does, and at `/` it is not answered 404 (`ui` `TestActionUploadHooks`)
