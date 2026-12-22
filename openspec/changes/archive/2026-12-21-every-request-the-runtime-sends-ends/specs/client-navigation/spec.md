## ADDED Requirements

### Requirement: A page refresh has a time limit
The fetch and the parse of the page of a refresh in place (`cx.RefreshPage`,
`ui.RefreshPage()`: its answer, its view and the code modules it names) SHALL
take at most the limit of a navigation in place, 30 seconds ("A navigation in
place has a time limit"). Past it the page SHALL load as a document, after the
leave guard's question, as the destination of a navigation does and as a
failed fetch of the refresh does, and no `templstack:error` SHALL be sent. A
page fetched and parsed within the limit SHALL be shown and leave no timer. A
refresh that a later refresh or a navigation aborts SHALL end silently, with
its timer cleared, and no timer or listener SHALL outlive a refresh.

#### Scenario: A fetch that hangs
- **WHEN** a refresh's fetch has no answer
- **THEN** nothing loads at 29.999 seconds, with one timer live; at 30 seconds the document loads with the guard's question (`ask`) and no timer is left (`browser` `navigateRefresh.limit.test.mjs`: `a refresh whose fetch hangs loads the page as a document at navigation's limit`)

#### Scenario: A parse that hangs
- **WHEN** the page is fetched and its parse (its code, its view) never ends
- **THEN** at 30 seconds the document loads with the guard's question, and nothing was shown (`browser` `navigateRefresh.limit.test.mjs`: `a refresh whose parse hangs (its code, its view) loads as a document too`)

#### Scenario: Just before the limit
- **WHEN** the page is fetched and parsed 100 ms before the limit
- **THEN** it is shown once, no timer is left, and nothing loads when the limit would have passed (`browser` `navigateRefresh.limit.test.mjs`: `a page fetched and parsed just before the limit is shown and leaves no timer`)

#### Scenario: Aborted by a later one
- **WHEN** a refresh is aborted by a later refresh or a navigation
- **THEN** its timer is cleared, and nothing loads and no warning is written when its limit passes (`browser` `navigateRefresh.limit.test.mjs`: `a refresh aborted by a later one or a navigation is silent at its limit`)
