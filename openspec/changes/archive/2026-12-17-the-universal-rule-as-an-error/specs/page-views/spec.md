# Spec Delta

## MODIFIED Requirements

### Requirement: Explain lists the verdicts
`templstack generate -explain` SHALL print, per route tree, `route tree
DIR`, one line per page sorted by pattern, `PATTERN  COMPONENT  VERDICT`,
then the page's notes, then the counts. VERDICT SHALL be `SSR+CSR` for a page
whose view navigates in the browser; `SSR+CSR; CSR navigation through the
server: WHY` for one whose view serves the development check while its
navigations go through the server; `CSR, ssr=false: the browser renders the
first load`; `SSR, csr=false: no runtime`; `SSR: //templstack:server` followed
by the mark's reason as written for a page marked `//templstack:server`; or
`SSR: WHAT (at FILE:L:C)` for a page the server alone renders. The counts
SHALL be `pages: N; SSR+CSR: N (K navigate through the server); ssr=false: N;
csr=false: N; server: N (views navigate after ui.ServerNavigation(false)
only); marked //templstack:server: N (todo: K); not universal: M`, the marked
pages being those that carry the mark (K those whose reason starts with
`todo:`) and M the pages that break the universal rule. After the trees it SHALL
print `universal rule: U of P pages universal; N marked //templstack:server (K
todo); M not universal; components marked //templstack:server: C`.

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

#### Scenario: Marked pages
- **WHEN** `-explain` runs over a tree with pages marked with a reason, with `todo:`, with none and by a package mark
- **THEN** their verdicts say `SSR: //templstack:server` and the reason, the counts say `marked //templstack:server: 6 (todo: 3); not universal: 3`, and the last line is the rule's (`cmd/templstack` `TestExplainUniversal`)

### Requirement: Explain lists every stop
`templstack generate -explain=all` SHALL print, for each route tree, each
page with its verdict as `-explain` does, and below it every stop of the page
(`CLASS  TEXT (at FILE:L:C)`, files from the working directory), the stops of
the body of each component of another file or package of the module that the
page calls following the call that names it, once, each with `in A > B`
naming the components that hold it; a component of another module SHALL not be
followed, a component written in Go SHALL be a stop of class `goComponent` and a
package that does not generate one of class `unresolved`. A page marked
`//templstack:server` SHALL list a stop of class `server` at its mark first,
followed by what its body holds. It SHALL then print `pages with a view: N of M;
marked: K (todo: T)` and, per class, `CLASS  on N pages`. With `-json` it SHALL
print one object per page: `tree`, `pattern`, `component`, `verdict`, `reason`
(the words after the page's mark) and `stops`, each stop with `class`, `text`,
`file`, `line`, `col`, `calls` and `under`. The classes include `callee`,
`goComponent`, `unresolved`, `guarded`, `stmt`, `classItem`, `styleExpr`,
`fail`, `paramType`, `float`, `doctype`, `unread`, `requestRead`, `ctxRead`, `rowState`
(state declared in a row whose element has no key or id) and `server`; a stop outside every class is `otherStop`.

#### Scenario: A page with stops of its own and of its callees
- **WHEN** `-explain=all` runs over a page with three stops that calls `widgets.Card`, which has two, and `Other`, which calls `widgets.Card` again
- **THEN** the page's own stops come in order, each `callee` stop is followed by the stops of the callee `in` its path, and `Card`'s are not repeated below `Other`

#### Scenario: Text and JSON
- **WHEN** `-explain=all` and `-explain=all -json` run over the page-view test trees
- **THEN** the output equals the pinned goldens

#### Scenario: The more specific class wins
- **WHEN** the text of each class row's stop is classed
- **THEN** it is classed as that row, so `rowState`, a row's own state, is no `declared`, which is broader (`internal/templgen` `TestStopClassRows`)

#### Scenario: Marked pages and reasons
- **WHEN** `-explain=all` and `-explain=all -json` run over a tree with marked pages
- **THEN** a marked page lists its `server` stop, the footer counts the marked pages, and each JSON object carries the page's `reason` (`cmd/templstack` `TestExplainUniversal`)
