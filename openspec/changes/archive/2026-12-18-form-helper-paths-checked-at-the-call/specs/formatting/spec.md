## ADDED Requirements

### Requirement: templ.URL of a function value's result in views and blocks
A view or a block that writes `href={ templ.URL(link(p)) }`, with `link` a
function value a component receives (a literal of the caller's, capturing
values or not), SHALL build, and the browser SHALL write the server's bytes for
it: a link
`templ.URL` refuses (`javascript:` in any case or after a space or a tab, a
control character before it, `?q=a:b`, `a:b/c`) is
`about:invalid#TemplFailedSanitizationURL`, and one it keeps (`//host/x`,
`./a:b/c`) is written as it is.

#### Scenario: A pager in a block
- **WHEN** a block over the string `s` passes a pager `templ.URL` links, literals returning `s` and `s` with the page, for each text of the suite and for ` JaVaScRiPt:alert(1)`, `//host/x`, `?q=a:b`, `a:b/c`, `./a:b/c` and `"\x01javascript:x"`
- **THEN** the browser's markup of each block equals the server's byte for byte, and at least one link was refused (`internal/coherence/blocks` `TestURLPagerCoherence`)

#### Scenario: A pager in a page's view
- **WHEN** a page gives the pager hostile links (`javascript:`, ` JaVaScRiPt:`, `java\tscript:`, `//host/`, `?q=a:b&page=`, `a:b/`, `./a:b/`, `MailTo:`) and, in a block over `Query("page")`, links built with `url.QueryEscape`, at `/urlpager` and `/urlpager?page=3`
- **THEN** the view's render equals the server's (`internal/coherence/pages` `TestPagesCoherence`)
