## ADDED Requirements

### Requirement: Call policy at declaration
`ui.NewProc0` to `ui.NewProc3` SHALL take an optional last argument, the call
policy: `ui.Overlap` (the default), `ui.Drop`, `ui.Latest` or `ui.Queue`.
More than one policy, or a value that is none of the four, SHALL panic at
start-up with a message naming the procedure.

#### Scenario: Declared with a policy
- **WHEN** a package declares `var pay = ui.NewProc1("shop.pay", payFn, ui.Drop)`
- **THEN** the program starts and the procedure has the policy `ui.Drop`

#### Scenario: Declared without a policy
- **WHEN** a package declares a procedure without a policy
- **THEN** the procedure has the policy `ui.Overlap`

#### Scenario: Two policies
- **WHEN** a procedure is declared with `ui.Drop, ui.Queue`
- **THEN** the program panics while starting, naming the procedure


### Requirement: The policy reaches the browser in the payload
The payload entry of a procedure capture SHALL be its name for `ui.Overlap`
and `[name, policy]` otherwise, with policy `drop`, `latest` or `queue`. The
policy names SHALL be pinned for server and browser by
`browser/testdata/procedures.json`.

#### Scenario: Default policy
- **WHEN** a handler that calls `double`, declared without a policy, is rendered
- **THEN** its payload entry for the procedure is `"math.double"`

#### Scenario: Drop policy
- **WHEN** a handler that calls `pay`, declared with `ui.Drop`, is rendered
- **THEN** its payload entry for the procedure is `["shop.pay","drop"]`

### Requirement: The server does not enforce the policy
The call endpoint SHALL serve every call it receives whatever the procedure's
policy: the policy is a browser behaviour. The documentation SHALL say that a
procedure whose effect must not happen twice has to enforce that on the
server, and that a call the browser replaced may still run to its end.

#### Scenario: Two calls of a dropping procedure
- **WHEN** two requests for a procedure declared with `ui.Drop` arrive at once
- **THEN** both run and both are answered
