## ADDED Requirements

### Requirement: Content names per tree
A tree's handler SHALL answer `runtime-HASH/exprs-X.js` and
`runtime-HASH/pages-X.js` only for the content of its own tree's files, and
its pages SHALL name those; a hand-mounted `ui.Assets()` in a program with
route trees only for the empty table and `null`.

#### Scenario: Two trees
- **WHEN** `web` and `lan` each serve `exprs.js` and `pages.js`
- **THEN** each handler answers its own content names with the immutable cache header and the other tree's with 404 and `no-store`

#### Scenario: Pages of two trees
- **WHEN** the same document is rendered by a page of `web` and a page of `lan`
- **THEN** each names its tree's files, and their head digests differ, so neither is shown in place of the other

#### Scenario: Browser files mounted by hand
- **WHEN** a hand-mounted `ui.Assets()` in a program of trees gets the content names of the empty table and of `web`'s `exprs.js`
- **THEN** it answers the first and 404 for the second
