## MODIFIED Requirements

### Requirement: Text files compressed
Files of the text types (scripts, stylesheets, JSON, web manifests, source
maps, SVG, plain text, Markdown, CSV, XML, HTML, WebAssembly, iCalendar, YAML,
WebVTT) of at most 4 MiB SHALL be held in memory and sent gzip-compressed to a
request that accepts gzip when that is shorter, with `Vary: Accept-Encoding`
and the ETag of the bytes sent. Their
compressions SHALL take turns with those of the framework's files: the
program runs at most one of them at a time.

#### Scenario: Gzip
- **WHEN** a request that accepts gzip asks for a large stylesheet of the set
- **THEN** the answer carries `Content-Encoding: gzip`, `Vary: Accept-Encoding` and an ETag other than that of the uncompressed answer
