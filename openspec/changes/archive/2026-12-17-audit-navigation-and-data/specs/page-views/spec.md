## ADDED Requirements

### Requirement: A failed read of a view navigation is told once
A view navigation whose read fails (an error, a panic of the resource's
function, a status the function chose) SHALL tell the error hook as the page's
`GET` navigation tells it, once for the request, with the same answer: the
fallback render's failure (`Kind: "page"`) is the one that tells, not the
batch's read, and two failing reads of which the page makes one are told as the
one the page makes. A page data request that no navigation follows SHALL tell the
resource's own failure, once, with kind `resource`.

#### Scenario: A read that fails
- **WHEN** a view navigation reads a resource that returns an error, panics or fails with a chosen status, and, in a second case, two failing reads
- **THEN** the answer equals the `GET` navigation's and the hook is told what the `GET` told, once (`ui` `TestViewNavigationTellsAsTheGETDoes`, `TestViewNavigationTellsAFailedReadOnce`)

#### Scenario: A page data request alone
- **WHEN** a page data request reads a resource that returns an error or panics
- **THEN** the answer is `200` and the hook is told once with kind `resource` (`ui` `TestPageDataWithoutNavigationTellsAFailedRead`)

### Requirement: A view navigation asks a live resource's audience behind the resource's chain
A view navigation SHALL read the generation of a live resource it was sent only
once the resource's own middleware chain handed the endpoint's request on, as the
live connection does, and before the resource's reads. A visitor that chain
refuses SHALL get its refusal and no code of the resource's package SHALL run
for them; one it admits SHALL get the frame document with the generation. An
audience function that fails or panics SHALL fail the navigation's reads as it
fails the page's render: the answer SHALL be the page's `GET` navigation answer,
the panic SHALL NOT leave the handler, and no read SHALL run after it.

#### Scenario: A guard that exempts its page by path
- **WHEN** the resource's chain refuses its endpoint's request without the cookie `member`, and a view navigation reads it, without and with the cookie
- **THEN** the first answer is `403 forbidden` and the audience function did not run; the second is `200` with the view header and the function ran once (`ui` `TestViewNavigationAudienceBehindTheResourcesChain`)

#### Scenario: An audience that panics
- **WHEN** the audience function panics and a view navigation reads the live resource and another
- **THEN** the answer equals the page's `GET` navigation, no panic leaves the handler, and only the page's own read ran (`ui` `TestViewNavigationAudiencePanics`)
