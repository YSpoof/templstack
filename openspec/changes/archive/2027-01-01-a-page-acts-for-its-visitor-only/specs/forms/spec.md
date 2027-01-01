## MODIFIED Requirements

### Requirement: Failed enhanced submission
Any other answer, a malformed 422 body, a network error, or an answer not read
whole within the form's time limit SHALL set `Failed()` as for procedures
(`status N`, `network`, `timeout`, `malformed response`, `stale page` for a
page of another build the visitor kept, `visitor changed` for the refusal of
another visitor's page, capability `browser-runtime`, "A refused act fails as
visitor changed") and keep the errors shown; a redirect
destination the navigation refuses SHALL set `redirect refused`, and a
submission over the limits `too large`. A submission stopped by `f.Cancel()` or
by the release of its page (`form-uploads`) SHALL NOT set `Failed()`. A
`timeout` SHALL leave `Pending()` false and the visitor free to submit again,
and SHALL NOT be sent again by the runtime ("A form submission in place has a
time limit" of `browser-runtime`).

#### Scenario: Server failure
- **WHEN** the answer is 500
- **THEN** `Failed()` is `status 500` and the errors shown before stay

#### Scenario: Stopped by the visitor
- **WHEN** a handler calls `f.Cancel()` while the request is under way
- **THEN** `Failed()` stays empty and the errors shown before stay

#### Scenario: No answer within the limit
- **WHEN** a submission has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout`, `Pending()` is false, one `templstack:error` with `{ kind: "form", name: "add", status: 0, reason: "timeout" }` is dispatched, and a second submit is sent (`browser` `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

#### Scenario: Another visitor's page
- **WHEN** a form is refused, or not sent, because the page is of another visitor
- **THEN** `Failed()` is `visitor changed` and what was typed stays (`browser/test/visitor.test.mjs`: `a refused form fails as visitor changed, and nothing else happens`; `browser/e2e/visitor` `TestVisitorActRefused`: `form`)
