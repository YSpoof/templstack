## MODIFIED Requirements

### Requirement: A failed read of a view navigation is told once
A view navigation whose read fails (an error, a panic of the resource's
function, a status the function chose) SHALL answer as the page's `GET`
navigation answers, and every failure of its reads SHALL be told to the error
hook exactly once: the failure the fallback render fails on itself is told as
the `GET` navigation tells it (`Kind: "page"`), not as the batch's read; a read
that failed in the batch only (arguments the page does not read, a failure that
does not come again, a read after the one the render stops at) SHALL be told
after the render, as the batch's (`Kind: "resource"`). When that render
ended with its context done, such a failure SHALL be told with the status of
the answer in place of its own: 503 while the client is there, 500 when it
went away. A page data request that
no navigation follows SHALL tell the resource's own failure, once, with kind
`resource`.

#### Scenario: A read that fails
- **WHEN** a view navigation reads a resource that returns an error, panics or fails with a chosen status
- **THEN** the answer equals the `GET` navigation's and the hook is told what the `GET` told, once (`ui` `TestViewNavigationTellsAsTheGETDoes`, `TestViewNavigationTellsAFailedReadOnce`)

#### Scenario: A failure the fallback render does not repeat
- **WHEN** a read fails in the batch and the fallback render does not fail on it, or stops at an earlier read
- **THEN** the answer equals the `GET` navigation's, and that failure is told once, after the render, with kind `resource` (`ui` `TestViewNavigationTellsEveryHeldFailure`)

#### Scenario: A page data request alone
- **WHEN** a page data request reads a resource that returns an error or panics
- **THEN** the answer is `200` and the hook is told once with kind `resource` (`ui` `TestPageDataWithoutNavigationTellsAFailedRead`)

#### Scenario: A render that ends with its context after a failed read
- **WHEN** a view navigation's read returns an error and the page's chain cancels the context of the render, the client still there
- **THEN** the answer is 503 and the hook is told once with kind `resource` and status 503 (`ui` `TestEndedRequestToldOnEveryPath`: `view_navigation,_the_page's_chain`)
