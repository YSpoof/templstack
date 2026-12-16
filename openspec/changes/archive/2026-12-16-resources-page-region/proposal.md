# Proposal

## Why

Resources and the page region (layouts kept on navigation) met: a page
swap bound the new region without its resource results, and the frame
digest did not cover a layout's followed reads.

## What Changes

- A layout's followed reads enter the frame digest; a page's do not.
- A page swap fills the cache with the new region's results, with the
  stamp of the page's fetch, before the region binds.

## Capabilities

### New Capabilities

### Modified Capabilities

- `resources`: two requirements added.

## Impact

`internal/render/resourceresult.go`, `internal/render/table.go`,
`browser/runtime.js`, `browser/navigatePage.js`, `browser/navigateSwap.js`,
`docs/resources.md`.
