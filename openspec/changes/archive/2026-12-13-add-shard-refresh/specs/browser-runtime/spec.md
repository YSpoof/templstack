## ADDED Requirements

### Requirement: Live shard instances per page
The runtime SHALL keep, per page, the live instances of each shard by name.
An instance SHALL join when it is bound and leave when its owner is
released, so instances of content that a render replaced or updated are
replaced by their successors. A page reached by in-place navigation SHALL
start with no instances but its own.

#### Scenario: Instance of replaced content
- **WHEN** a nested shard's parent renders again and a handler then refreshes the nested shard
- **THEN** only the nested shard's new instance sends a request

#### Scenario: Navigation
- **WHEN** a visitor navigates in place from a page with `results` to a page without it, and a procedure answer there names `hello.results`
- **THEN** no shard request is sent

### Requirement: Refresh on a shard capture
The object the runtime gives an expression for a shard capture SHALL have a
`refresh()` method that renders that shard's live instances on the page
again. A payload entry that is not a non-empty string SHALL make the binding
fail with a console report, as for any malformed capture.

#### Scenario: Malformed shard capture
- **WHEN** a handler's payload holds `5` for a capture of descriptor `h`
- **THEN** the binding is skipped and the console names its reference
