## ADDED Requirements

### Requirement: SnapshotVisitor in a directory's middleware
A directory's middleware MAY call `ui.SnapshotVisitor` for every request it
runs on, outside a page's render too: on the resource endpoint, in a page data
request, in a view navigation and on the riders of a procedure's and a form's
answer it SHALL not panic and the answer SHALL be that of the same request
without the call (status, header with no `Set-Cookie`, body). A view navigation
SHALL name the visitor the page on screen was rendered for, so the frame
matches, and one sent from a page of another visitor SHALL be answered as the
page's `GET` navigation. At a live connect the chain SHALL return and leave the
open frame as it is. In a wrapper around `Handler()`, which runs before the
request's record exists, `ui.SnapshotVisitor` SHALL panic, naming itself and
saying that the context belongs to no request the framework serves, before any
answer is written.

#### Scenario: Off a page render
- **WHEN** a resource's chain names the visitor, for the endpoint, a page data request, a view navigation and the riders
- **THEN** each answer equals the same request's without the call, no failure is told (`ui` `TestSnapshotVisitorInChainOutsideARender`)

#### Scenario: Another visitor
- **WHEN** a view navigation is sent as from a page that names no visitor to a page whose chain names one
- **THEN** the answer is the `GET` navigation's (`ui` `TestSnapshotVisitorInChainViewNavigationOfAnotherVisitor`)

#### Scenario: A live connect
- **WHEN** a connection lists a resource whose chain names the visitor
- **THEN** the open frame equals that of the connection without the call (`ui` `TestSnapshotVisitorInChainAtLiveConnect`)

#### Scenario: In a wrapper
- **WHEN** a wrapper around `Assets()` or a page calls it
- **THEN** it panics with `ui.SnapshotVisitor: the context belongs to no request the framework serves`, and nothing was written (`ui` `TestSnapshotVisitorInWrapperPanics`)
