## ADDED Requirements

### Requirement: A data block in ui.Head is refused with its own message
A `<script>` element of the type `application/ld+json` or `application/json`
(the type stripped of ASCII white space and read without case, a character
reference decoded) inside `ui.Head` SHALL fail the render as any refused head
content does, with the error `ui.Head holds <script type="TYPE">, a data block;
put it in the page's body: a head that differs from page to page makes every
navigation a document load`, TYPE in lower case. Any other script SHALL keep
its error, saying it counts toward the head digest.

#### Scenario: Data blocks and other scripts
- **WHEN** a head holds `<script type="application/ld+json">{}</script>`, `<SCRIPT TYPE="application&#47;json">{}</SCRIPT>` and `<script type=" Application/JSON ">{}</script>`, and then `<script type="text/plain">x</script>` and `<script src="/x.js"></script>`
- **THEN** the first three are refused with the data block's message, the last two with `ui.Head holds <script>, which counts toward the head digest` (`ui` `TestPageHeadRefused`, `TestPageHeadDigestTwin`)

### Requirement: A page writes structured data as the server's bytes
A resource that returns a whole data block, built with the JSON encoder and
`EscapeForHTML(true)`, written in the page's body with `templ.Raw`, SHALL be
rendered with the bytes the resource returned: for hostile data (`</script>`,
`<!--`, `&`, quotes, `</SCRIPT`) the data between the element's tags holds no
`<`, `>` or `&`, so it can neither end the element nor open a comment, and
U+2028 and non-ASCII characters stay as they are.

#### Scenario: Hostile data
- **WHEN** the pages case `/structureddata` is got, whose resource returns a product with the name `</script><script>alert(1)</script> <!-- &amp; "q" 'q' U+2028 é😀 </SCRIPT` and a description `<b>&</b>`
- **THEN** the document holds the exact data block with `</script><script>...`, `&` for each `&`, the U+2028 and `é😀` unescaped, and its data holds none of `<`, `>`, `&` (`internal/coherence/pages` `TestStructuredDataBytes`)
