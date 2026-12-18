## ADDED Requirements

### Requirement: The blocks coherence suite covers the URL rule, styles and hostile text
The blocks coherence suite SHALL render, in the browser and on the server, the
cases `URLNames` and `StyleText` and the hostile cases, and each block's markup
SHALL equal the server's byte for byte and its signals those its markers name.
`URLNames` writes each text into attributes that hold a URL by each part of the rule
(the list of names after the `data-` or namespace prefix is cut, or a name that
holds `src`, `uri` or `url`, in any case; `cite`, `poster`, `xmlns:`) and into ones
that do not; `StyleText` writes it as the value of a property and of a custom
property. The texts SHALL include a safe scheme in upper and mixed case
(`HTTPS://Example.com/a?b=c`, `MailTo:a@b.c`), a colon after a slash (`a/b:c`), and,
one character of a style's value each, a function (`url(x)`), a second declaration
(`red;blue`), an escape, a star, a slash, a priority, a list and a quote, so that a
renderer that lets one through, that compares a scheme by case, or that lacks one
part of the URL rule SHALL fail. The hostile cases (`view/hostile`) SHALL write constant
text, comments, names, attribute values and Go constants that would end a JavaScript
string, a template literal, a comment or a script element, locals named as
JavaScript's reserved words, every spelling of a URL attribute, and row keys from
data (the separator and the prefixes of the browser's slots, an empty key, a key
twice, keys in the children of a call); the table of the cases SHALL be
JavaScript the browser parses. Every hostile case SHALL build (none is rendered once
by the server, which would compare nothing) and its generated files SHALL be
current, with no character outside a string escape in the table's text that would
end a line or a string of it.

#### Scenario: URL names and style values
- **WHEN** `URLNames` and `StyleText` are rendered for each text of the suite
- **THEN** the browser's markup and signals equal the server's (`internal/coherence/blocks` `TestBlocksCoherence`: cases `URLNames`, `StyleText`)

#### Scenario: Hostile cases
- **WHEN** the cases `Static`, `Constants`, `Contexts`, `Names`, `Keys` and `RowsInChildren` are rendered for each hostile text and key list
- **THEN** each block has one region whose browser markup equals the server's and whose signals match (`internal/coherence/blocks` `TestHostileCoherence`)

#### Scenario: The cases build and are current
- **WHEN** `view/hostile` is generated
- **THEN** it has no warning, every generated file equals the one on disk (`run templstack generate internal/coherence/blocks/view/hostile` otherwise), and the table holds no character outside a string escape that is below U+0020 (except a tab) or above U+007E (`internal/coherence/blocks` `TestHostileCasesBuildAndAreCurrent`)
