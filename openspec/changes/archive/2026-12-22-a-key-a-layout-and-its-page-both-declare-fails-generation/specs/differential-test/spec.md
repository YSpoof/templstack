## MODIFIED Requirements

### Requirement: An ssr=false page renders its view in both runs
A navigation in place to an `ssr=false` page is rendered by its view in the
browser, with server navigations on too: the test SHALL expect `browser` as the
rendering of its navigation in both runs, and compare the regions as for any
page. The server still renders such a page whole where its view does not render
it (a view navigation that falls back, a prefetch, a form shown again), so a
page of this mode is not left out of what generation checks.

#### Scenario: The tool page of page_modes
- **WHEN** the test of `page_modes` navigates to `/tool`, marked `//templstack:page ssr=false`
- **THEN** both runs are rendered by the browser, and their regions are compared (`examples/page_modes` `TestDifferPageModes`)
