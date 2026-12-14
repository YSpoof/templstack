## ADDED Requirements

### Requirement: Overlapping calls by default
With the policy `overlap` every call SHALL be sent at once and each answer
SHALL reach its own handler.

#### Scenario: Overlap by default
- **WHEN** a handler calls a procedure declared without a policy twice before the first answer
- **THEN** two requests are sent and each handler gets its own result

### Requirement: Dropping calls
With the policy `drop` a call made while a call of the procedure is under way
on the page SHALL NOT be sent.

#### Scenario: Dropped double click
- **WHEN** a button calls `pay`, declared with `ui.Drop`, and is clicked twice before the first answer arrives
- **THEN** one request is sent and the first click's handler gets the result

### Requirement: Latest call wins
With the policy `latest` a new call SHALL be sent at once and the request of
the call under way SHALL be aborted; that call's answer, result or redirect,
SHALL be ignored.

#### Scenario: Replaced search
- **WHEN** an input handler calls `search`, declared with `ui.Latest`, for `a` and then for `ab` before the first answer arrives
- **THEN** the request for `a` is aborted, and only the result for `ab` reaches a handler

### Requirement: Queued calls
With the policy `queue` a call SHALL be sent only after every earlier call of
the procedure on the page has ended, in the order the calls were made. A
failed call SHALL NOT stop the calls behind it; a call answered with a
redirect SHALL drop every call waiting behind it; a waiting call whose page
part is released SHALL NOT be sent.

#### Scenario: Queued saves
- **WHEN** a handler calls `save`, declared with `ui.Queue`, three times in a row
- **THEN** the second request is sent after the first answer and the third after the second

#### Scenario: Failure in a queue
- **WHEN** the first of two queued calls fails
- **THEN** the second is sent after it

#### Scenario: Redirect in a queue
- **WHEN** the first of two queued calls is answered with a redirect
- **THEN** the second is not sent and its handler stops

### Requirement: Dropped and replaced calls stop the handler quietly
A call that is dropped or replaced SHALL reject with an error that stops the
handler at the `Call`, as a redirected call does: the statements after it
SHALL NOT run, nothing SHALL be reported in the console, and `Failed()`
SHALL NOT change. An effect function that made the call SHALL stop the same
way.

#### Scenario: Statement after a dropped call
- **WHEN** a handler runs `n.Set(pay.Call(1)); done.Set(true)` and its call is dropped
- **THEN** neither `n` nor `done` change and the console holds nothing

#### Scenario: Failure of a replaced call
- **WHEN** a call of a `ui.Latest` procedure is replaced and its aborted request fails
- **THEN** `Failed()` keeps its value

### Requirement: Pending under a policy
`Pending()` SHALL be `true` while a call of the procedure is under way or
waiting in its queue. A dropped call SHALL NOT change it. Under `latest` it
SHALL stay `true` from the first call until the latest call ends.

#### Scenario: Pending across a replacement
- **WHEN** a `ui.Latest` procedure is called, called again before the answer, and the second answer arrives
- **THEN** `Pending()` is `true` until the second answer and `false` after it

### Requirement: Procedure entries are checked
The runtime SHALL accept as a procedure's payload entry only a non-empty name,
or a pair of a non-empty name and `drop`, `latest` or `queue`. It SHALL skip,
with a console error, a binding whose entry has another form, and one whose
entry gives a procedure another policy than an earlier entry of the same page.

#### Scenario: Unknown policy
- **WHEN** a payload holds `["shop.pay","overlap"]` for a procedure
- **THEN** the binding is skipped and the console names it

#### Scenario: Two policies on one page
- **WHEN** one binding gives `shop.pay` the policy `drop` and another on the same page `queue`
- **THEN** the second binding is skipped and the console names it
