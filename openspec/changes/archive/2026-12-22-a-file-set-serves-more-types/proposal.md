## Why

`ui.Files` types a file from a fixed table, and any extension outside it goes
as `application/octet-stream`. Calendars, YAML, subtitles, several audio and
video formats and zip archives that an application ships were downloads of an
unknown type: a browser plays no such audio or video by its element reliably,
and `<track>` wants `text/vtt`.

## What Changes

- The table (`ui/files.go`, `fileTypes`) gains `.ics`, `.yaml`, `.flac` and
  `.m4a`, and then `.yml`, `.vtt`, `.opus`, `.aac`, `.mov` and `.zip`.
- `.ics`, `.yaml`, `.yml` and `.vtt` are text types: held in memory and sent
  gzip-compressed. The others are binary: streamed, with ranges.
- None is a document type, so no answer of one carries a
  `Content-Security-Policy`. An unknown extension stays
  `application/octet-stream`.
- `docs/files.md` lists the new extensions.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `application-files`: MODIFIED "Content types" (the types of the ten
  extensions, the extension counts in any case) and "Text files compressed"
  (the list of text types, which now also names Markdown and CSV, text types
  that the list had left out).

## Impact

`ui/files.go`, `ui/files_test.go`, `docs/files.md`. Specification only: no
code is changed here.
