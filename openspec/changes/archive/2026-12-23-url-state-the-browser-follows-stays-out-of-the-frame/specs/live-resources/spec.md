## MODIFIED Requirements

### Requirement: Live resources of kept layouts
A layout that shows a live resource the browser follows SHALL count in the frame digest by name and arguments, not by its value, on a page that names its visitor, in every form the browser follows (text, attribute, block); a read the browser does not follow, a resource that is not live and a page that names no visitor SHALL count with the value, as SHALL a span or block body that captures a signal the server set or a form whose outcome the page shows (capability `client-navigation`, requirement "Where a layout's URL state still counts"). A navigation in place that keeps such a layout SHALL ask again, once and quietly, for every set it shows when the destination holds another generation than the one the live connection knows current, and ask nothing when it holds that one.

#### Scenario: A moved value, the same frame
- **WHEN** two renders differ only in the value of a live resource a layout shows as text, as an attribute or as a block, for the same arguments and the visitor `v1`
- **THEN** their frame digests are equal; other arguments make them differ

#### Scenario: What stays in the digest
- **WHEN** the resource is not live, or the read is static, or the page names no visitor
- **THEN** a different value makes a different frame digest

#### Scenario: A destination of the same generation
- **WHEN** a region swap's destination holds generation 5, the one the kept layout listed
- **THEN** the layout keeps its value and no resource request is sent (`browser/test/navigate.regionLiveResource.test.mjs`: `a region swap whose destination holds the same generation of a kept layout's live resource asks nothing`)

#### Scenario: A destination of another generation
- **WHEN** a region swap's destination holds generation 9 while the connection knows 5, and its table does not bring the layout's set
- **THEN** the layout keeps its value, one request asks for every set shown (the layout's and the region's), and its answer replaces the values (`browser/test/navigate.regionLiveResource.test.mjs`: `a region swap whose destination holds another generation of a kept layout's live resource asks once, quietly, for every set it shows`)
