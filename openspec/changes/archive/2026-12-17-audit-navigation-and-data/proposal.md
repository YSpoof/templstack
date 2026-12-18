# Proposal

## Why

The audit of the browser's navigation, views, resources, live connection and
runtime, and of the server's page data and view navigation, found each of these,
with a test written for the finding:

- a kept element (`Keep()`) rendered for one visitor was carried into the page
  rendered for another after a sign-out or sign-in shown in place;
- a click on a link that changes only URL state, while a navigation in place
  still waited for its answer, left that navigation running, and its page
  replaced the one the visitor chose to stay on; the History driver also
  cancelled the prefetch of links in view for such a change;
- a link whose address is no URL (`http://[`) threw in the prefetch observer's
  batch and later in every navigation's end; a link with credentials in its
  address was taken over and dead;
- the boot of an `ssr=false` page refused its own address when the query held a
  backslash or was long; a view navigation in a slash tree built a redirect the
  form rule refuses, and the server's own HTTP redirect, for the same
  destination, was a redirect answer the runtime refuses;
- an update of a reactive URL attribute was sanitised by the framework's rule
  only, not by templ's after it, so one value gave a dead link after an update
  and a live one on a first render; the URL rule lowered an attribute's name
  with `toLowerCase`, not as the server does;
- a view navigation whose read failed told the error hook for the batch's read
  and again for the fallback render; it read a live resource's generation, so
  ran its audience function, before the resource's own middleware, and a rider
  read it for the mutation's request;
- a live resource whose turn came while its page was released kept the turn, so
  after four such pages no frame refreshed anything; a frame of generation 0
  passed for the generation a page held;
- the names of procedures and shards in the browser were any non-empty text,
  and `..` became the last segment of a request's path;
- generated code that names a file no package registered panicked at a request.

## What Changes

Requirements for each, in the capability they belong to. Some of the findings
are internal (a data race, quadratic work, a stack overflow on a long address)
and have tests but no requirement; the tasks list the few that were added to
their capability anyway.

## Capabilities

### Modified Capabilities

- `client-navigation`, `page-modes`, `page-views`, `live-resources`,
  `application-files`, `service-worker`, `browser-runtime`, `shards`.

## Impact

`browser` (`navigatePage.js`, `navigateHistory.js`, `navigateRules.js`,
`prefetch.js`, `bootView.js`, `runtime.js`, `navigateView.js`, `bind.js`,
`live.js`, `resource.js`, `policy.js`, `shardMarker.js`, `shardRefresh.js`),
`ui` (`viewnav.go`, `pagedata.go`, `resourceride.go`, `slash.go`,
`assets.go`, `fileurls.go`, `serviceworker.go`, `gen/gen.go`).
