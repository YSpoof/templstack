## ADDED Requirements

### Requirement: Frame digest sections
The frame digest SHALL hash each of its parts (before the head, between the
head and the region, after the region, the layouts' table entries) after
its length, so no content can stand for a boundary between them.

#### Scenario: Boundary moved
- **WHEN** two documents hold the same bytes outside their regions, split differently around them
- **THEN** their frame digests differ
