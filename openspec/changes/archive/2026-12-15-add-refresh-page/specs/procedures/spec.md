## ADDED Requirements

### Requirement: Procedures refresh the page
`cx.RefreshPage()` inside a procedure SHALL make its successful answer carry
`X-Templstack-Refresh-Page: 1`; inside a form's function it SHALL make the
stay answer of a submission of the runtime carry it. The runtime SHALL then
refresh the page in place instead of rendering the shards the answer names.
An answer that redirects, fails, or answers a document submission SHALL NOT
carry the header.

#### Scenario: Procedure answer
- **WHEN** a procedure calls `cx.RefreshPage()` and returns
- **THEN** the answer carries `X-Templstack-Refresh-Page: 1`, and the page is refreshed with the visitor's typed text kept

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.RefreshPage()` and `cx.Redirect("/done")`
- **THEN** the answer is the redirect answer without the header

#### Scenario: Form that stays
- **WHEN** a form's function calls `cx.Stay()` and `cx.RefreshPage()` for a submission of the runtime
- **THEN** the stay answer carries the header and the page is refreshed after the stay

#### Scenario: Form without a stay
- **WHEN** a form's function calls `cx.RefreshPage()` without `cx.Stay()`
- **THEN** the answer is its redirect answer without the header

#### Scenario: Document submission
- **WHEN** a form submitted without JavaScript calls `cx.Stay()` and `cx.RefreshPage()`
- **THEN** the answer is the 303 to the page, without the header
