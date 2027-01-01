## ADDED Requirements

### Requirement: The hooks of another visitor's page
The `begin`, `sign` and `complete` hooks of another visitor's page SHALL be
refused as every act is (capability `sessions`, "An act of another visitor's
page is refused"), before their body is read. The `abort` hook SHALL run, and
its answer SHALL carry `X-Templstack-Session: changed`: it frees only an upload
a token the server sealed names, which the page that began it holds, and
refused it would stay in the store.

#### Scenario: The hooks that write
- **WHEN** `begin`, `sign` or `complete` is sent from another visitor's page, with a good body and with one that does not decode
- **THEN** each is answered the 412 of the refusal and no hook runs (`ui` `TestDirectHookVisitor`)

#### Scenario: Abort
- **WHEN** `abort` is sent from another visitor's page
- **THEN** it runs, is answered 204 and marked (`ui` `TestDirectHookVisitor`: `abort`)

## MODIFIED Requirements

### Requirement: An answered hook keeps its outcome
A hook of `begin`, `sign` or `complete` that is answered SHALL keep its
outcome, however long it took within its limit: a 400 SHALL be the field error
of its file as "Failed uploads" says; a 422 SHALL show the errors it carries
(the `sign`'s the field error of its file) and abort the uploads begun; a 412
SHALL fail the submission with `Failed()` `stale page`, or `visitor changed` for
the refusal of another visitor's page (capability `browser-runtime`, "A refused
act fails as visitor changed"); any other status
`status N`; a 2xx whose body is no JSON object, or lacks what the hook
answers, `malformed response`, each as a failed submission with
`templstack:error`. A redirect (a 3xx, such as an authentication proxy's to a
sign-in page) SHALL be an answer: the three hooks SHALL be sent with
`redirect: "manual"`, and one answered with a redirect SHALL fail the
submission with `Failed()` `redirect refused`, `templstack:error` of kind
`form`, the form's name, status 0 and reason `redirect refused`, and the
uploads begun aborted. The `abort` hook SHALL keep `redirect: "error"`: nobody
reads its answer.

#### Scenario: A hook answered with a redirect
- **WHEN** the `begin`, the `sign` or the `complete` is answered with a redirect
- **THEN** `Pending()` is false, `Failed()` is `redirect refused`, the field's error is empty, one `templstack:error` `{ kind: "form", name: "post", status: 0, reason: "redirect refused" }` is dispatched, the uploads begun are aborted (no abort after a `begin`), the three hooks were sent with `redirect: "manual"` and the abort with `"error"` (`browser` `formDirect.answers.test.mjs`: `a begin answered with a redirect fails the submission: redirect refused, with the event`, `a sign ...`, `a complete ...`)

#### Scenario: A 200 whose body the network cuts
- **WHEN** the body of the 200 answer of a `begin`, a `sign` or a `complete` fails at the network while it is read
- **THEN** the file fails with its field error as for a hook without an answer (`browser` `formDirect.answers.test.mjs`: `a begin whose 200 body the network cuts fails its file`, `a sign ...`, `a complete ...`)

#### Scenario: A 200 that is no object
- **WHEN** the answer of a `complete` is a 200 whose body is `{` or the number 5
- **THEN** `Failed()` is `malformed response` and the field's error is empty (`browser` `formDirect.answers.test.mjs`: `a 200 whose body is no JSON, or no object, stays malformed`)

#### Scenario: Another status
- **WHEN** the `begin` is answered 500
- **THEN** `Failed()` is `status 500` and the field's error is empty (`browser` `form.direct.test.mjs`: `a hook's 500 is failed()`)

#### Scenario: A 400 and a 422 of begin
- **WHEN** the `begin` is answered 400, and in another submission 422 with errors
- **THEN** the first is the field's error and the second shows its errors, with the uploads begun aborted (`browser` `form.direct.test.mjs`: `a begin 400 is the field's error`, `a begin 422 shows its errors and aborts the uploads begun`, `a complete 422 shows its errors`)

#### Scenario: A hook of another visitor's page
- **WHEN** a hook is refused because the page is of another visitor
- **THEN** `Failed()` is `visitor changed` (`browser/test/visitor.test.mjs`: `a refused upload hook fails as visitor changed, and nothing else happens`)
