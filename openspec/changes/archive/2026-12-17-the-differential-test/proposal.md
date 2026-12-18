# Proposal

## Why

A page's view renders in the browser what the server renders, and the
coherence suites prove it for case pages written to cover constructs. They
cannot prove it for the pages applications write. The examples are such
pages, and nothing compared the server's render of each with the browser's.
Three defects of views (a kept element that changed identity, a state
identity shifted by a block, a title the browser wrote differently) were found
by hand in the examples; the repository needs the comparison to run over every
page, and to fail when one differs.

## What Changes

- `internal/differ` is the differential test: for every page of an example
  route tree whose view navigates in the browser, a headless Chrome navigates
  to it once with the server rendering (`ui.ServerNavigation(true)`) and once
  with the browser rendering (`ui.ServerNavigation(false)`), each from a fresh
  server, and compares the page region, its structure, the nodes kept across
  the navigation, the title and the path, before and after one interaction.
- It sets aside what differs by design, listed in the spec.
- An `ssr=false` page renders its view in both runs; a page whose document
  load answers 404 is compared as any other.
- A page `pages.js` names a view of that the tree's list lacks fails the test;
  a page listed as a known difference that turns out equal fails it.
- A token is replaced only where tokens sit; the bodies of islands are compared
  after both runs loaded them, only their start comments are set aside.
- A page that cannot be compared fails unless its entry in the tree's list gives
  a `Skip` with the reason, and a `Skip` on a page that can be compared fails.
- A tree gives the address the scout starts at (`Start`) and the visitor every
  request comes from (`Visitor`); a start that does not answer 200 fails with its
  message; a target that redirects within the site is compared where it lands.
- A fixture that drifts between renders (`internal/differ/testdata/drift`) makes
  the run fail naming the page; `scripts/e2e.sh` runs the differential test's own
  tests.
- Each example tree holds `differ_e2e_test.go` with its list and calls
  `differ.Run`; three small trees run always, the rest with
  `TEMPLSTACK_DIFF=1`.
- An element's attributes are compared in the order of their names.
- Each tree's regions go to a directory of its own and each page to a name no
  other page has; `differ.Patterns` lists the pages of a tree that need no
  address and no skip.
- The known differences, with their reasons, are the pages whose output
  changes from one render to the next (four: the time, a count of renders,
  and two layouts whose frame digest changes) and three whose island counts
  its server renders.

## Capabilities

### New Capabilities

- `differential-test`: the repository's own proof that a view navigation
  renders what a server navigation renders, over the example pages.

## Impact

`internal/differ` (compare.go, scout.go, driver.go, known.go, run.go, report.go,
serve.go, chrome.go), `examples/*/differ_e2e_test.go`.
