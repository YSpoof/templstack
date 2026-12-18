## ADDED Requirements

### Requirement: The unread-fields warning counts what the page renders
The warning that a view lists the read of a resource whose fields the page
never reads SHALL count the reads of what the page renders, not of what its
file reads: a field read only by a component marked `//templstack:server`, by a
component the page does not render, or by a Go function such a component calls
SHALL be named as read nowhere. A field a method the page calls reads, or a
component of another file the page renders reads, SHALL count as read. The
reads of a component a view lists count that component's function the same
way. The texts SHALL say `read nowhere by the page`, and `by that component` for
a component's.

#### Scenario: Five pages of one file set
- **WHEN** `GoFunc`, `Marked`, `Method`, `Shown` and `Whole` of `testdata/viewfields` list the reads of `rc`, `ra`, `rb`, `person` and `rd`
- **THEN** the warnings name `field C.Email` (read only by a Go function of a component the page does not render), `field A.Email` (by a marked component), `field B.Email` (a method reads `Name`), `fields Person.Email, Person.Secret`, and `field D.Email` (a component of another file reads `Name`), each as `the resource R is read by the view of page P, so its whole result reaches the browser on a navigation: ... read nowhere by the page; return a view type that holds only what the page shows` (`internal/templgen` `TestViewReadsCountThePageOnly`)
