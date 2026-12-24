## MODIFIED Requirements

### Requirement: Which meta and link elements count
A `meta` element SHALL be left out of the digest only when it has no
`http-equiv` and every `name`, `property` and `itemprop` it carries is
descriptive. A `link` SHALL count when its `rel` holds `stylesheet`, it has
`as="style"`, or it carries an event attribute. The render's token SHALL
never enter the digest, so a reactive attribute on a head element does not
change it. An `=` where an attribute's name starts SHALL be read as the
name's first character, as the HTML parser reads it, so that what follows it in
the tag counts as written. The head scan and `ui.Head` SHALL end a comment
where the HTML parser ends it, at `<!-->`, `<!--->`, `-->` or `--!>`, and raw
text only at its own element's end tag. A head the scanner cannot read SHALL still give
equal digests for equal pages.

#### Scenario: Meta with a behavior name among descriptive ones
- **WHEN** a `meta` carries `name="description"` and `itemprop="referrer"`
- **THEN** it counts, since not every name is descriptive

#### Scenario: Preloaded style link
- **WHEN** two pages differ only in a `link rel="preload" as="style"`
- **THEN** their digests differ

#### Scenario: Reactive attribute in the head
- **WHEN** a head element carries a reactive attribute and the page is rendered twice, with different tokens
- **THEN** the digests are equal

#### Scenario: Head the scanner cannot read
- **WHEN** the same page with a malformed head is rendered twice
- **THEN** the digests are equal

#### Scenario: An equals sign before a name
- **WHEN** a head gains `<link = rel="stylesheet" href="/c.css">`, or a `meta` with `= http-equiv="refresh"` beside `name="description"`
- **THEN** its digest differs from the digest without it (`ui` `TestHeadDigestTable`, `a stylesheet after a stray equals sign`, `a refresh after a stray equals sign`)

#### Scenario: Attributes as a browser reads them
- **WHEN** a tag holds `>` in a quoted value, or an `=` or a quote where an attribute's name starts
- **THEN** the head scan ends the tag and reads its attributes as the HTML parser does (`ui` `TestScanTag`)

#### Scenario: Names that start with an equals sign
- **WHEN** a head gains `<link =rel="stylesheet">`, or a `meta` with `=http-equiv="refresh"` beside `name="description"`
- **THEN** its digest is that of the head without it (`ui` `TestHeadDigestTable`, `a link with an =rel`, `a meta with an =http-equiv`)

#### Scenario: Where a comment ends
- **WHEN** a stylesheet link follows `<!-->`, `<!--->` or a comment ended by `--!>`, and a head gains only such comments
- **THEN** the link counts and the comments alone do not (`ui` `TestHeadDigestTable`, `a stylesheet after <!-->`, `a stylesheet after <!--->`, `a stylesheet after --!>`, `a comment ended by --!>`, `empty comments`)

#### Scenario: Where raw text ends
- **WHEN** a `style` holds `</stylex>` before its end tag and a stylesheet link follows, or a `title` holds `</titles>` or ends with a quoted `>` in its end tag before what reads like a link
- **THEN** the link after the `style` counts and the text of the `title` does not (`ui` `TestHeadDigestTable`, `a title with a longer end tag`, `a title's end tag with a quote`)

#### Scenario: ui.Head ends them alike
- **WHEN** `ui.Head` gets a stylesheet or a `style` after `<!-->` or a comment ended by `--!>`, or a `title` that holds only `</titles>`
- **THEN** it refuses the first two as content that counts toward the head digest and the last as an unclosed `<title>` (`ui` `TestPageHeadRefused`)
