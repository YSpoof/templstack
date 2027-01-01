## MODIFIED Requirements

### Requirement: Redirect after an enhanced submission
On 204 with `X-Templstack-Redirect` the runtime SHALL clear the form's errors
and go to the destination as a redirected procedure call does, with
`Pending()` true, and a second submit ignored, until it is shown or, loaded
as a document, until the page is hidden (`pagehide`, so a page restored
from the back-forward cache is usable) or 30 seconds passed without it (a
204, a download, Stop); no input ends it. When another navigation takes the
redirect's place before its page was shown, both SHALL last until that one
ended, and the events of the answer SHALL NOT be dispatched ("A redirect
whose place another navigation takes", capability `procedures`). A
destination equal to the current URL SHALL replace the history entry.

#### Scenario: Redirect in place
- **WHEN** the answer is 204 with `X-Templstack-Redirect: /welcome`
- **THEN** `/welcome` is shown in place, one history entry is pushed, and `Pending()` stays true until then

#### Scenario: Double click
- **WHEN** the visitor clicks the submit button twice, or again once the redirect answer arrived, while the destination loads as a document
- **THEN** one submission is sent and the function runs once

#### Scenario: Submitted before the page is ready
- **WHEN** the form is submitted in place before the navigation module has loaded and the answer redirects to `/welcome`
- **THEN** `/welcome` loads as a document ("A redirect answer is never dropped" of client-navigation)

#### Scenario: A link while the destination is fetched
- **WHEN** a submission is redirected to `/b` and the visitor follows a link to `/c` before `/b` is shown
- **THEN** `Pending()` stays `true` until `/c` is shown, and the events of the answer are not dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, form: superseded by a link, pending until that page is shown`, `<driver>, form: the page of the navigation that took its place gets none of its events`)
