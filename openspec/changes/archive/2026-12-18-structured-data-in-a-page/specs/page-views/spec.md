## ADDED Requirements

### Requirement: A data block in ui.Head stops the view
A page's view SHALL stop at a `<script>` element among the children of
`ui.Head` whose first constant `type` attribute, stripped of ASCII white space
and in lower case, is `application/ld+json` or `application/json`, with `calls
ui.Head with <script type="TYPE">, a data block; put it in the page's body: a
head that differs from page to page makes every navigation a document load`,
its place at the element. Any other script SHALL keep its stop,
`writes a <script> element`, in the class `script`.

#### Scenario: Data blocks and a script
- **WHEN** a page calls `ui.Head` with `<script type="application/ld+json">{"@type":"Thing"}</script>`, one with `<script type=" Application/JSON ">{}</script>`, and one with `<script src="/x.js"></script>`
- **THEN** the first two stop with `calls ui.Head with <script type="application/ld+json">, a data block; ...` and `... <script type="application/json">, a data block; ...` at their elements, the third with `writes a <script> element`, and the server's refusal of the same blocks says the same (`internal/templgen` `TestHeadDigestAgrees`; `ui` `TestPageHeadDigestTwin`)

### Requirement: The view writes structured data as the server does
The view of a page that writes a whole data block a resource returned with
`@templ.Raw(...)` SHALL render the same bytes as the server, for hostile data
alike.

#### Scenario: The coherence page
- **WHEN** the page `/structureddata` renders on the server and its view in the browser
- **THEN** the page regions are equal (`internal/coherence/pages` `TestPagesCoherence`, `/structureddata`)
