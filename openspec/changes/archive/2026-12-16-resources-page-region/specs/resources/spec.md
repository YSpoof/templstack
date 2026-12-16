## ADDED Requirements

### Requirement: Resources in the frame of layouts
The frame digest SHALL cover the results of a layout's followed reads and
SHALL leave out those of the page's.

#### Scenario: Two pages reading other sets
- **WHEN** two pages of one layout read posts at 1 and at 2
- **THEN** they announce the same frame

#### Scenario: A layout's value differs
- **WHEN** a layout's followed read gives another result with the same markup
- **THEN** the page announces another frame

### Requirement: A page swap and the resource cache
A page swap SHALL put the new region's resource results in the cache
before the region binds, skipping the resources refreshed since the page
was fetched.

#### Scenario: A swap to a page of another set
- **WHEN** a navigation swaps the region to a page that reads posts at 2
- **THEN** posts at 2 shows with no resource request, and the layout keeps its value
