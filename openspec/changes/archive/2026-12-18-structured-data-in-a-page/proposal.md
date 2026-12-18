# Proposal

## Why

Structured data (JSON-LD) is a `<script type="application/ld+json">` data block
the HTML parser never executes. The development check reported it as a script
in `templ.Raw` text, `ui.Head` refused it with the message of an executable
script, and nothing pinned the bytes a page writes for hostile data.

## What Changes

- The development check of `templ.Raw` text in the browser reports a script
  only when it is executable: a data block (`application/ld+json`,
  `application/json`, the type trimmed and compared without case) is not
  reported, every other script is, also beside a data block.
- `ui.Head` refuses a data block at generation and at render with its own
  message: put it in the page's body, since a head that differs from page to
  page makes every navigation a document load. Any other script keeps its
  refusal.
- The recipe (`docs/migrationrecipes.md`): a resource returns the whole
  element, the page writes it with `templ.Raw`; a coherence page pins the
  server's bytes for hostile data and the view's equal them.

## Capabilities

### Modified Capabilities

- `forms`, `page-rendering`, `page-views`

## Impact

`browser/formRender.js`, `ui/pagehead.go`, `internal/templgen/blockhead.go`;
`internal/coherence/pages` (`/structureddata`); `docs/`.
