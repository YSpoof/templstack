# Spec Delta

## ADDED Requirements

### Requirement: Rest patterns in the page list
A pattern ending in `/{...}` SHALL match its prefix and every path below it:
`/files/{...}` matches `/files`, `/files/a` and `/files/a/b`. The other
pattern forms SHALL match as before.

#### Scenario: Deep path under a rest pattern
- **WHEN** `/files/{...}` is in the list and a visitor clicks a link to `/files/a/b`
- **THEN** the destination is fetched and shown in place

#### Scenario: Prefix itself
- **WHEN** a visitor clicks a link to `/files`
- **THEN** the destination is fetched and shown in place

#### Scenario: Neighbouring path
- **WHEN** a visitor clicks a link to `/filesx`
- **THEN** it loads as a document

### Requirement: Entries that are never pages
A path that matches an entry of the page list starting with `!` SHALL NOT be a
page: a link to it loads as a document and is not requested in advance, even
when a page pattern also covers it.

#### Scenario: Handler under a rest page
- **WHEN** the list holds `/files/{...}` and `!/files/export`, and a visitor clicks a link to `/files/export`
- **THEN** it loads as a document and nothing was requested in place first

### Requirement: The most specific entry decides
Among all entries of the page list that match a path, page entries and `!`
entries, the most specific SHALL decide, as the standard mux does: a literal
segment beats `{}`, which beats `{...}`. With equal patterns the `!` entry
SHALL win.

#### Scenario: Rest page, endpoint and page
- **WHEN** the list holds the rest page `/{...}`, the endpoint `!/api/{}` and the page `/api/docs`
- **THEN** a link to `/api/docs` is a page and a link to `/api/x` is not

#### Scenario: Equal patterns
- **WHEN** the list holds both `/files/export` and `!/files/export`
- **THEN** a link to `/files/export` is not a page
