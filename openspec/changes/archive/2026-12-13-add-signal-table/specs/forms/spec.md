## ADDED Requirements

### Requirement: Form errors written once per render
In a page or shard answer with a signal table, a form that the render's
markers capture SHALL be written in each marker as its name, and its errors,
as they were at the first capture, once in the table as `[NAME, ERRORS]`.
The browser SHALL keep one state per form name, created from the first
entry it reads, as it does for inline captures.

#### Scenario: Errors of many rows
- **WHEN** a page shows a failed submission whose fifty rows each have three markers that capture the form
- **THEN** the page holds the error map once, in the table, and every field shows its error

#### Scenario: Form state across a shard answer
- **WHEN** a shard answer's table holds the form with no errors while the page's form shows an error
- **THEN** the form's state stays the page's, as with an inline capture
