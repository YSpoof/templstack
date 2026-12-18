## MODIFIED Requirements

### Requirement: Explain lists the verdicts
`templstack generate -explain` SHALL print, per route tree, `route tree
DIR`, one line per page sorted by pattern, `PATTERN  COMPONENT  VERDICT`,
then the page's notes, then the counts. VERDICT SHALL be `SSR+CSR` for a page
whose view navigates in the browser; `SSR+CSR; CSR navigation through the
server: WHY` for one whose view serves the development check while its
navigations go through the server; `CSR, ssr=false: the browser renders the
first load`; `SSR, csr=false: no runtime`; or `SSR: WHAT (at FILE:L:C)` for
a page the server alone renders. The counts SHALL be `pages: N; SSR+CSR: N
(K navigate through the server); ssr=false: N; csr=false: N; server: N (views
navigate after ui.ServerNavigation(false) only)`.

#### Scenario: A tree with every verdict
- **WHEN** `-explain` runs over a tree with qualifying and stopped pages
- **THEN** the output matches the pinned golden

#### Scenario: A page of each mode
- **WHEN** `-explain` runs over pages marked `ssr=false` and `csr=false`
- **THEN** their lines say `CSR, ssr=false: the browser renders the first load` and `SSR, csr=false: no runtime`, and the counts say `ssr=false: 1; csr=false: 1`

#### Scenario: A read the server alone makes
- **WHEN** a page with a view reads a resource in `{{ }}`
- **THEN** a `note: the view reads R (at FILE:L:C)` line follows the page's line

#### Scenario: Every stop
- **WHEN** `-explain=all` runs over a `csr=false` page
- **THEN** it lists the stop `csrFalse`, `csr=false: the page loads no runtime`, with its place
