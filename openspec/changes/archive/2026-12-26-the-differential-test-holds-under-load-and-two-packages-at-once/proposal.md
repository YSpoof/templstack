## Why

On a loaded machine the differential test failed or counted differently for
reasons that are no defect of a page: the first load of a runtime took more
than 20 seconds, and the development check's request was made or cancelled by
how fast the next step came. With two packages running at once, both write the
one combined report.

## What Changes

- A run waits a minute, not 20 seconds, for its start page's runtime, and its
  server lives 3 minutes, not 2.
- After a first view navigation to a route a run waits for the development
  check's request, 5 seconds at most, and settles again.
- The combined report holds every tree when packages write it at once, and is
  never read half written.
- `scripts/e2e.sh` takes `E2E_P`, how many packages run at once (default 1);
  the `diff` step of `scripts/gate.sh` sets 2. No requirement names the
  script's inputs, so none changes for this.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `differential-test`: MODIFIED "Every page that navigates is navigated twice",
  "The report names a file for each page, in a directory for each tree" and
  "The known differences".

## Impact

`internal/differ` (`chrome.go`, `driver.go`, `run.go`, `report.go`),
`scripts/e2e.sh`, `scripts/gate.sh`. No page, no runtime and no generated file
changes.
