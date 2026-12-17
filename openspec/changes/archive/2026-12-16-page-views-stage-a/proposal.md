# Proposal

## Why

Client-rendered pages need two things before any navigation can use them:
a browser function that renders a page region from data (a view), and a
request that answers a page's resource reads without rendering. This stage
builds both, uses them for nothing but a development check and a
measurement, and leaves every production page's bytes unchanged, so the
owner's gates (data answer at least 2x smaller in gzip than a navigation's
on a 500-row page; server CPU per navigation at least 2x lower) can be
measured on real code.

## What Changes

- The generator judges every page (the page check): a page whose body
  follows the rules of a block, with page-level state, blocks of its own
  and reads of its package's resources and procedures, gets a view;
  any other page names its first stop. `templstack generate -explain`
  lists the verdicts. `//templstack:server` keeps a page, or a directory's
  pages, server-only.
- A view is registered from the page's generated `init`; in development
  only it is served at `view-X.js` in the runtime directory and the page
  render records it in the signal table's member `v`, with the region's
  resource reads.
- In development the runtime renders the region with the view on first
  load and reports the first difference, or a read only one side makes, in
  the console.
- A POST to a page's URL with `X-Templstack-Data: 1` (the page data
  request) answers the results of the resource reads its body names, for
  pages with a view, as a batch of resource endpoint calls behind the
  page's middleware. It is live in production; no runtime sends it yet.
- `uitest` gains `PageData`, `Read` and `HasView`.

## Capabilities

### New Capabilities

- `page-views`: the page check, views, the development check, the page data
  request.

### Modified Capabilities

- `routing`: the `//templstack:server` directive (added requirement).
- `test-helpers`: `PageData`, `Read`, `HasView` (added requirement).
- `guarded-code`: "Code request recognition": a view module's address too.

## Out of scope

Rendering a navigation in the browser, a navigation cache, views in
production, frame freshness for a data request, reads that depend on other
reads.
