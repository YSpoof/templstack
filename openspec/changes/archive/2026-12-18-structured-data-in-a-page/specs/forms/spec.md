## ADDED Requirements

### Requirement: Only an executable script in templ.Raw is reported
The development check of the text `templ.Raw` writes in the browser SHALL
report a script element only when the HTML parser would run it, and SHALL
NOT report a data block: a script whose first `type` attribute, stripped of
ASCII white space and compared without case, is `application/ld+json` or
`application/json`. Every other script SHALL be reported: no `type`, an empty
one, `module`, `text/javascript`, `text/plain`, a type with a suffix or with a
character other than ASCII white space around it (a vertical tab, a no-break
space), a type written with a character reference, a `data-type` attribute, a
data block that is not the first `type`, and a tag that does not end. Text
that holds a data block followed by an executable script SHALL be
reported, also when the data block's own text holds `</script><script>`.
Nothing SHALL be reported in production, and the markup SHALL be written as it is.

#### Scenario: A data block is written and not reported
- **WHEN** `templ.Raw` writes `<script type="application/ld+json">{"name":"</script>"}</script>` in development
- **THEN** the text is written as it is and nothing is reported (`browser` `formRender.test.mjs`: `templ.Raw goes in unescaped; a script element is reported once in development`)

#### Scenario: What is executable and what is inert
- **WHEN** `executableScript` reads the sixteen texts of executable scripts (among them `<script>x()</script>`, `<script type="module">`, `<script type="\vapplication/json">`, a no-break space after the type, `application/&#106;son`, a data block followed by `<script>x()</script>`) and the thirteen of data blocks (among them `<SCRIPT TYPE=" Application/LD+JSON\n\t">`, single-quoted and unquoted types, `<script/type="application/json" id="d">`, an unterminated data block, a data block holding `<script>`)
- **THEN** it is true for each of the first and false for each of the second (`browser` `formRender.test.mjs`: `an executable script element is one whose type is no data block's, as the HTML parser decides`)
