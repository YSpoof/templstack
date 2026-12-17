## ADDED Requirements

### Requirement: Page data and views in tests
`c.PageData(path, uitest.Read(res, args...)...)` SHALL send the page data
request of the page at path and return its answer, whose `Item(i)` reads
read i as `Resource`'s answer does; `c.HasView(pattern)` SHALL report
whether that page has a view, and fail the test for a pattern no tree has.

#### Scenario: Items
- **WHEN** a test reads a page's resource through `PageData`
- **THEN** `uitest.Value` of its item equals `uitest.Embedded` of the first load

#### Scenario: Unknown pattern
- **WHEN** `HasView` gets a pattern no route tree has
- **THEN** the test fails

#### Scenario: The root page
- **WHEN** `HasView` gets `/` or `/{$}` for a root page with a view
- **THEN** both are true
