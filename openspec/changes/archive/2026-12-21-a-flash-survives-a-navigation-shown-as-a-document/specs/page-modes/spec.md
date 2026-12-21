## MODIFIED Requirements

### Requirement: A csr=false page is rendered on the server alone
A route marked `csr=false` SHALL render with no script element, no preload
link, no head or frame attribute, no signal table and no region comments, on
a document load and on a navigation, keeping the markup of its layouts and
page and its status. A navigation to it SHALL be answered without a head
attribute, so that the runtime loads it as a document, with the headers of a
page; when the request names the head on screen in `X-Templstack-Head` and the
page rendered with 200, the answer SHALL be the short answer of capability
`flash-messages` ("A flash survives a navigation shown as a document"), `204 No
Content`, which the runtime loads as a document too. The page SHALL have no view:
it is not in the views `pages.js` names even when the tree lists one and views are on, and its page data request SHALL
be answered 404 with `Cache-Control: no-store`, nothing of the page or of any
resource running, and no view navigation SHALL be taken. An error page a
`csr=false` page falls back to SHALL keep the runtime. A form's failed
submission to the route SHALL answer 422 with the full document, with no
runtime.

#### Scenario: No runtime
- **WHEN** a `csr=false` page in a layout is requested, as a document and as a navigation
- **THEN** the answer is 200 and holds none of `<script`, `modulepreload`, `data-templstack-`, `<!--ts=`, `<!--ts& `, `<!--/ts& `, and keeps the layout's stylesheet and navigation, the page's markup and `</html>`; the same page of another mode holds all of them

#### Scenario: A navigation to it
- **WHEN** the runtime's navigation requests a `csr=false` page
- **THEN** the answer carries no `data-templstack-head` and no frame digest, and the page header and `Vary: X-Templstack-Navigate`

#### Scenario: A navigation to it naming the head on screen
- **WHEN** the runtime's navigation requests a `csr=false` page and names a head digest in `X-Templstack-Head`
- **THEN** the page renders once and the answer is a 204 with no body, `X-Templstack-Page` and `Cache-Control: no-store` (`ui` `TestCSRFalseNavigationIsADocument`)

#### Scenario: An error page
- **WHEN** a `csr=false` page fails and the application's error page answers
- **THEN** the answer is 500 with the error page and its `<script`

#### Scenario: No view
- **WHEN** a tree lists a view for a `csr=false` route and views are on
- **THEN** `pages.js` does not name it and the route's mode is `csr=false` and its view none; its page data request is answered 404, no-store, and no resource runs

#### Scenario: A failed form
- **WHEN** a form of a `csr=false` page fails validation
- **THEN** the answer is 422 with the page's error and no `<script`
