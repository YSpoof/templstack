# Proposal

## Why

Four facts about a set of files (`ui.Files`) were built, some with a test,
none in the spec:

- Markdown and CSV files answered as `application/octet-stream`, which a
  browser downloads; and the table was meant to be the framework's alone,
  the same on every host, with no test that a type the host registers stays
  out.
- A `?v=` query on a plain address looks like a version but names none; the
  answer must stay `no-cache` so a wrong or stale value never pins a file for
  a year.
- A set is an `http.Handler`: an application's host rule goes around it.
- An `.svg` or `.xml` file opened as a document (a link, a navigation, an
  iframe, an object, an embed) runs script with the site's origin. The spec
  said only that a set is for files the application ships.

## What Changes

- `.md` is `text/markdown; charset=utf-8` and `.csv` `text/csv;
  charset=utf-8`, text types as the others; a type the host registers
  (`mime.AddExtensionType`) is never read.
- A query is never a version: `?v=` on a plain address keeps `no-cache`; a
  hashed address keeps its answer with any query.
- A set behind `ui.HostsFunc` answers by the application's rule.
- An answer for an `.svg` or `.xml` file carries
  `Content-Security-Policy: script-src 'none'`, added beside a policy the
  application already set; no other type carries it. Images, CSS
  `url(...)` and `<use href>` of a sprite still work.

## Capabilities

### Modified Capabilities

- `application-files`: "Content types" modified; four requirements added.

## Impact

`ui/files.go` (`fileTypes`, `documentTypes`); `docs/files.md`,
`docs/security.md`. An application that served an `.svg` or `.xml` file of a
set that needs script as a document (an interactive SVG opened directly)
loses it: such a file is not for a set.

## Untested

Built, with no test (`ui/files.go`, the `documentTypes` check in
`ServeHTTP`): the policy on a 404, 405 or 500 answer is not asserted (the
header is added after the name resolves, so those answers carry none); the
Chrome case below was written and had not been run when this change was
written.
