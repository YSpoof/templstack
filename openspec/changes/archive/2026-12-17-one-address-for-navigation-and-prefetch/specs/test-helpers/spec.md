# Spec Delta

## MODIFIED Requirements

### Requirement: Page data and views in tests
`c.PageData(path, uitest.Read(res, args...)...)` SHALL send the page data
request of the page at path and return its answer, whose `Item(i)` reads
read i as `Resource`'s answer does; `c.HasView(pattern)` SHALL report
whether that page has a view, and `c.RendersInBrowser(pattern)` whether the
browser renders it on navigation, both in the route tree the client's handler
hands an address of that page to, so that with two trees that both have the
pattern each tree's client answers for its own. Both SHALL fail the test for a
pattern that tree does not have.

#### Scenario: Items
- **WHEN** a test reads a page's resource through `PageData`
- **THEN** `uitest.Value` of its item equals `uitest.Embedded` of the first load

#### Scenario: Unknown pattern
- **WHEN** `HasView` gets a pattern no route tree has
- **THEN** the test fails

#### Scenario: The root page
- **WHEN** `HasView` gets `/` or `/{$}` for a root page with a view
- **THEN** both are true

#### Scenario: Two trees with one pattern
- **WHEN** two route trees of one binary both have the pages `/` and `/members`, the second with views, and a client of each tree's handler asks `HasView` and `RendersInBrowser`
- **THEN** the first tree's client gets false for both patterns, the second's true, and each tree's `pages.js` names no view of the other
