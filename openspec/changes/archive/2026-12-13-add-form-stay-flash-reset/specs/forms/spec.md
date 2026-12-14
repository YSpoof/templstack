# Spec Delta

## MODIFIED Requirements

### Requirement: Success answers
When the function returns `nil`, a document submission SHALL be answered 303
with `Location` the destination of `cx.Redirect`, or else the page's URL
without `_form`. A runtime submission (`X-Templstack-Request: 1`) SHALL be
answered 204 with `X-Templstack-Redirect` holding the same destination, or
`X-Templstack-Stay` after `cx.Stay` (`1`, or `keep` with `ui.KeepValues`),
`Cache-Control: no-store` and no body.
A destination the destination rule refuses SHALL give a logged 500.

#### Scenario: Redirect without JavaScript
- **WHEN** the function calls `cx.Redirect("/welcome")` and returns `nil` for a document submission
- **THEN** the answer is 303 with `Location: /welcome`

#### Scenario: No destination named
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/signup?_form=signup`
- **THEN** the answer is 303 with `Location: /signup`

#### Scenario: Events of a submission in place
- **WHEN** the function calls `cx.Emit("app:saved", "x")` and succeeds
- **THEN** a runtime submission's 204 carries `X-Templstack-Emit`, dispatched after the destination is shown or at once after a stay, and a document submission's 303 carries none

#### Scenario: Runtime submission
- **WHEN** the function calls `cx.Redirect("/welcome")` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Redirect: /welcome` and `Cache-Control: no-store`

#### Scenario: Stay without JavaScript
- **WHEN** the function calls `cx.Stay()` and returns `nil` for a document submission to `/items?_form=add`
- **THEN** the answer is 303 with `Location: /items`

#### Scenario: Stay with the runtime
- **WHEN** the function calls `cx.Stay()` and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Stay: 1`, `Cache-Control: no-store`, no `X-Templstack-Redirect` and no body

#### Scenario: Stay keeping the values
- **WHEN** the function calls `cx.Stay(ui.KeepValues)` and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Stay: keep`; for a document submission it is the 303 to the page itself

### Requirement: Cookies of a submission
Cookies the function set SHALL be sent with a success and with a 422; an
answer with a 5xx status SHALL send none. A flash set by the function
(`flash-messages`) SHALL travel as a cookie only with a redirect answer or a
document answer whose render did not show it: the 422 and the stay answer of
a runtime submission carry it in `X-Templstack-Flash` instead.

#### Scenario: Cookie before a refusal
- **WHEN** the function sets a cookie and returns `ui.Invalid("Email", "is taken")`
- **THEN** the 422 carries the cookie

#### Scenario: Flash before a refusal
- **WHEN** the function sets a cookie, calls `ui.Flash(cx, "info", "x")` and returns `ui.Invalid("Email", "is taken")` for a runtime submission
- **THEN** the 422 carries the cookie, `X-Templstack-Flash` and no cookie `flash`

## ADDED Requirements

### Requirement: Staying on the page
`cx.Stay()` in a form's function SHALL make its success answer the stay
answer. `cx.Stay` and `cx.Redirect` SHALL each replace the other's choice:
the last call decides. A stay SHALL NOT change a failure: an error returned
after `cx.Stay` is answered as without it. `cx.Stay` called in a procedure or
a stream SHALL panic, naming `cx.Stay`.

#### Scenario: Redirect after a stay
- **WHEN** the function calls `cx.Stay()`, then `cx.Redirect("/done")`, and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Redirect: /done` and no `X-Templstack-Stay`

#### Scenario: Stay after a redirect
- **WHEN** the function calls `cx.Redirect("/done")`, then `cx.Stay()`, and returns `ui.Invalid("Name", "is taken")`
- **THEN** the answer is the failure, 422 with the error for `Name`

#### Scenario: Stay in a procedure
- **WHEN** a procedure calls `cx.Stay()`
- **THEN** the call is answered 500 and the log names `cx.Stay`

### Requirement: Keeping the values after a stay
`cx.Stay(ui.KeepValues)` SHALL make the success answer the stay answer that
keeps the controls' values (`X-Templstack-Stay: keep`). A later `cx.Stay`
SHALL replace an earlier one's option. Another value of `ui.StayOption`
SHALL panic, naming `cx.Stay`.

#### Scenario: Last option wins
- **WHEN** the function calls `cx.Stay(ui.KeepValues)`, then `cx.Stay()`, for a runtime submission
- **THEN** the answer carries `X-Templstack-Stay: 1`

#### Scenario: Unknown option
- **WHEN** the function calls `cx.Stay(ui.StayOption(7))`
- **THEN** the answer is a logged 500 whose log names `cx.Stay`

### Requirement: Staying in place after an enhanced submission
On 204 with `X-Templstack-Stay` `1` or `keep` and no `X-Templstack-Redirect`
header the runtime SHALL, in this order, clear the form's errors and
`Failed()`, reset the form's controls to their default values unless the
marker is `keep`, ask for the shards the answer names, end `Pending()`,
dispatch `templstack:flash` when the answer carries a flash
(`flash-messages`), then dispatch the answer's events on the window, and
SHALL NOT navigate or add a history entry.

#### Scenario: Dialog stays open
- **WHEN** a form in an open `<dialog>` is answered with the stay answer and `X-Templstack-Emit: [["app:added","Ann"]]`
- **THEN** the URL and the history do not change, the dialog stays open, the errors are empty, and `app:added` is dispatched with `Pending()` false

#### Scenario: Several entries in a row
- **WHEN** the visitor adds an item and the answer is the stay answer
- **THEN** the form's controls hold their default values again and the next submit sends a new request

#### Scenario: Values kept
- **WHEN** the visitor saves a dialog's form and the answer carries `X-Templstack-Stay: keep`
- **THEN** the controls hold what the visitor typed and the errors are empty

### Requirement: Malformed stay answers
A 204 with `X-Templstack-Stay` and any `X-Templstack-Redirect` header, the
empty one included, or with `X-Templstack-Stay` other than `1` and `keep`,
SHALL set `Failed()` to `malformed response` and change nothing else.

#### Scenario: Both headers
- **WHEN** a 204 carries `X-Templstack-Stay: 1` and `X-Templstack-Redirect: /x`
- **THEN** `Failed()` is `malformed response` and nothing navigates

#### Scenario: Empty redirect header beside the stay
- **WHEN** a 204 carries `X-Templstack-Stay: 1` and an empty `X-Templstack-Redirect`
- **THEN** `Failed()` is `malformed response` and nothing navigates

### Requirement: Refreshing shards after a stay
A stay answer to a runtime submission SHALL carry `X-Templstack-Refresh`
naming the shards of `cx.Refresh`, as a procedure's answer does, and the
runtime SHALL render every instance of each on the page again, as after a
procedure call. A redirect answer and the answer to a document submission
SHALL carry no `X-Templstack-Refresh`.

#### Scenario: List under the form
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Stay()` for a runtime submission
- **THEN** the 204 carries `X-Templstack-Refresh: items`, the shard `items` is asked for again, and it is pending when the form's events are dispatched

#### Scenario: Refresh with a redirect
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Redirect("/items")`
- **THEN** the 204 carries no `X-Templstack-Refresh`

#### Scenario: Refresh without JavaScript
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Stay()` for a document submission
- **THEN** the 303 carries no `X-Templstack-Refresh`

### Requirement: Resetting a form's errors
`f.Reset()` in a handler SHALL clear the page's errors of form `f` and its
`Failed()`. It SHALL NOT change the values of the controls, nor stop a
submission under way: that submission's answer sets the state as usual. On
the server `Reset` SHALL do nothing.

#### Scenario: Dialog opened again
- **WHEN** a 422 showed `is taken` for `Email`, the visitor closes the dialog, and the handler of the button that opens it calls `add.Reset()`
- **THEN** `add.Error("Email")` and `add.Failed()` are empty and the typed values stay

#### Scenario: Reset on the server
- **WHEN** Go code on the server calls `add.Reset()`
- **THEN** nothing happens

### Requirement: An error goes away when its field is edited
On `input` or `change` from a control of a form with the marker whose `name`
has an error in the page's state of that form, the runtime SHALL remove that
error only; the other errors and the form-level error (`""`) SHALL stay.

#### Scenario: Typing in a field in error
- **WHEN** `Email` shows `is taken`, `Name` shows `is required`, and the visitor types in the `Email` input
- **THEN** `signup.Error("Email")` is empty and `signup.Error("Name")` is `is required`

#### Scenario: Field without an error
- **WHEN** the visitor types in a control whose name has no error
- **THEN** the form's errors do not change

#### Scenario: Checkbox
- **WHEN** `Terms` shows `must be accepted` and the visitor checks the box
- **THEN** `signup.Error("Terms")` is empty
