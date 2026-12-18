## MODIFIED Requirements

### Requirement: A wrapper around the handler reaches every read
A wrapper an application puts around `Handler()` (a value in the context, a
deadline, a cancel at the end of the request) SHALL reach every function the
framework runs for a request: a resource's function, from `cx` and from
`cx.Request()`, on the endpoint, in a page data request, in a view navigation,
inline in a render and in the answers of a procedure and a form that carry
resources; and the audience function of a live resource, on the paths that ask
it and when a connection lists it, whose open frame is then followed by no
stale frame. The wrapper's deadline SHALL be the deadline of every read's
context and of the audience function's, and the context SHALL end with the
request. A read that waits on its context SHALL return when the client's
context is cancelled and when the deadline passed: for a cancelled client the
endpoint, a page data request, a view navigation and a page whose inline read
fails its render SHALL answer nothing (no error page is tried), and a rider
SHALL not run, its mutation's answer standing; for a deadline that passed they
SHALL answer 503, and as for a cancelled client for a rider. Neither SHALL be
told to the error hook.

#### Scenario: The wrapper's value
- **WHEN** a wrapper puts a value in the context, and a resource is read on each path
- **THEN** the function sees it from `cx` and `cx.Request()`, and the audience function sees it on the paths that carry its generation (`ui` `TestWrapperValueReachesEveryRead`)

#### Scenario: At a live connect
- **WHEN** a connection lists a live resource behind the wrapper
- **THEN** the audience function sees the wrapper's value and deadline, the open frame names the audience's generation and nothing follows it (`ui` `TestWrapperValueAtLiveConnect`)

#### Scenario: The deadline and the end of the request
- **WHEN** a wrapper sets a deadline and cancels when the request ends
- **THEN** each read's context has that deadline and is cancelled afterwards, on each path (`ui` `TestWrapperDeadlineAndCancel`)

#### Scenario: A cancelled client and a passed deadline
- **WHEN** a read waits on its context while the client's context is cancelled, and while the wrapper's deadline passed
- **THEN** the function returns with its context done, and the answers are those above, nothing told to the error hook (`ui` `TestWrapperCancelledParent`, `TestWrapperDeadlinePassed`)
