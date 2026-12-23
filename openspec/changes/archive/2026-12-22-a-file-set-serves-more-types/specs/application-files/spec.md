## MODIFIED Requirements

### Requirement: Content types
The `Content-Type` SHALL come from a fixed table of extensions in the
framework, the same on every host and never read from the host's own types,
and be `application/octet-stream` for any other, an extension the host
registers included; the content SHALL never be sniffed, and every answer
SHALL carry `X-Content-Type-Options: nosniff`. The extension SHALL count in
any letter case. A `.md` file SHALL be sent as `text/markdown; charset=utf-8`
and a `.csv` file as `text/csv; charset=utf-8`. A `.html` or `.htm` file
SHALL be sent as `text/plain; charset=utf-8`. An `.svg` or `.xml` file SHALL
carry a policy that runs no script ("SVG and XML files run no script as a
document").

A `.ics` file SHALL be sent as `text/calendar; charset=utf-8`, a `.yaml` file
as `application/yaml`, a `.flac` file as `audio/flac` and a `.m4a` file as
`audio/mp4`.

A `.yml` file SHALL be sent as `application/yaml`, a `.vtt` file as
`text/vtt; charset=utf-8`, an `.opus` file as `audio/ogg`, an `.aac` file as
`audio/aac`, a `.mov` file as `video/quicktime` and a `.zip` file as
`application/zip`.

#### Scenario: Known and unknown extensions
- **WHEN** the set serves `app.js`, `logo.png`, `page.html` and `data.bin`
- **THEN** their types are `text/javascript; charset=utf-8`, `image/png`, `text/plain; charset=utf-8` and `application/octet-stream`

#### Scenario: The same on every host
- **WHEN** the host registers `.zzhost` as `text/x-zzhost` and the set serves `notes.md`, `rows.csv`, `a.txt`, `a.json`, `app.webmanifest`, `a.wasm`, `a.js.map`, `a.svg`, `a.avif`, `a.webp`, `a.woff2`, `favicon.ico`, `a.xml`, `a.pdf`, `LICENSE` and `a.zzhost`
- **THEN** their types are `text/markdown; charset=utf-8`, `text/csv; charset=utf-8`, `text/plain; charset=utf-8`, `application/json`, `application/manifest+json`, `application/wasm`, `application/json`, `image/svg+xml`, `image/avif`, `image/webp`, `font/woff2`, `image/x-icon`, `application/xml`, `application/pdf`, `application/octet-stream` and `application/octet-stream`, each with `nosniff` (`ui` `TestFilesContentTypesFixed`)

#### Scenario: Calendars, YAML, FLAC and M4A
- **WHEN** a request that accepts gzip asks the hashed address of `cal.ics`, `conf.yaml`, `song.flac`, `song.m4a`, `SONG.FLAC` or `CAL.ICS`, each of 1000 bytes, and then asks `Range: bytes=0-9` of the audio files
- **THEN** their types are `text/calendar; charset=utf-8`, `application/yaml`, `audio/flac`, `audio/mp4`, `audio/flac` and `text/calendar; charset=utf-8`, each a 200 with `nosniff` and no `Content-Security-Policy`; the calendars and the YAML file are gzip-compressed; the audio files are not, and each range answers 206 with the first ten bytes and `Content-Range: bytes 0-9/1000` (`ui` `TestFilesExtraTypes`)

#### Scenario: Short YAML names, subtitles, further audio, video and archives
- **WHEN** a request that accepts gzip asks the hashed address of `conf.yml`, `subs.vtt`, `voice.opus`, `song.aac`, `clip.mov` or `pack.zip`, each of 1000 bytes, and then asks `Range: bytes=0-9` of the last four
- **THEN** their types are `application/yaml`, `text/vtt; charset=utf-8`, `audio/ogg`, `audio/aac`, `video/quicktime` and `application/zip`, each a 200 with `nosniff` and no `Content-Security-Policy`; the first two are gzip-compressed; the last four are not, and each range answers 206 with the first ten bytes and `Content-Range: bytes 0-9/1000` (`ui` `TestFilesExtraTypes`)

### Requirement: Text files compressed
Files of the text types (scripts, stylesheets, JSON, web manifests, source
maps, SVG, plain text, Markdown, CSV, XML, HTML, WebAssembly, iCalendar, YAML,
WebVTT) of at most 4 MiB SHALL be held in memory and sent gzip-compressed to a
request that accepts gzip when that is shorter, with `Vary: Accept-Encoding`
and the ETag of the bytes sent.

#### Scenario: Gzip
- **WHEN** a request that accepts gzip asks for a large stylesheet of the set
- **THEN** the answer carries `Content-Encoding: gzip`, `Vary: Accept-Encoding` and an ETag other than that of the uncompressed answer
