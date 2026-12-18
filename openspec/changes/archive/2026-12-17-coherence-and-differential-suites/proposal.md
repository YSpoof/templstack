# Proposal

## Why

The audit mutated the browser's renderer, the generator and the page views by
hand and ran the suites that promise "the browser writes what the server
writes". Some mutations passed:

- a view whose two states took each other's identity passed the pages suite:
  the identities were compared as sets over the whole region, and the markers'
  payloads, which name them, were set aside before the markup was compared,
  though a page refresh, a kept element and a shard's request pair state by
  identity;
- the blocks suite had no case for the URL rule by attribute name, for safe
  schemes in upper case, or for a style's value, so `templ.URL`'s twin without
  its case fold, a URL rule without the names that hold `src`, `uri` or `url`,
  and a style value with parentheses, a semicolon, a star, a slash, a comma or a
  quote all passed;
- the blocks suite had no hostile cases: text that ends a JavaScript string, a
  template literal or a script element, names, locals named as reserved words,
  row keys from data;
- an entry of the differential test's list of known differences let the whole
  page differ and a failed run pass: a regression on any of seven listed pages
  went unseen.

## What Changes

- The pages suite lists, per marker in the markup's order, the identities its
  entry captures, and compares them with the server's payloads.
- The blocks suite gains the cases `URLNames` and `StyleText`, with eleven texts
  that each make a mutation fail, and the hostile cases (`view/hostile`), which
  must all build and be current.
- The known differences excuse only what their entry reads: the time, the counts
  of renders, the count used as a key, or the render alone; the runs are compared
  again as the entry reads them and must be equal there, and a failed run fails.

## Capabilities

### Modified Capabilities

- `page-views`: the pages coherence suite.
- `reactive-structure`: the blocks coherence suite.
- `differential-test`: the known differences.

## Impact

`internal/coherence/pages` (`driver.js`, `pages_test.go`,
`markersignals_test.go`), `internal/coherence/blocks` (`blocks_test.go`,
`hostile_test.go`, `view/cases_urlnames.templ`, `view/hostile`),
`internal/differ` (`differ.go`, `known.go`, `report.go`).
