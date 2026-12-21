# Proposal

## Why

Three branches merged with no change of their own:

- A prefetch of a link to a page the browser renders from its view fetched the
  page's `GET`, and a press fetched nothing there, so the click either sent
  the view's data request after all or took a server-rendered page: hovering a
  link did not make the click cheaper, and the first navigation to a route
  after a hover was the server's.
- The development check of a page's view rendered at the address the window
  held once the module had loaded, so a page left meanwhile reported a false
  "the browser renders it differently from the server"; and the differential
  test's harness ended its waits too soon (a fetch's answer shown after it
  resolved, a URL state not yet written, a view module fetched before the
  warm-up).
- The kept State's generator rules (behind the internal switch, off in every
  release) treated as known territory what no template writes: a call of a Go
  function that returns a component, a structure without a header, a `Derived`
  given whole, a package-level variable or a function's result as a constant
  argument, and the statements and text that render a component or give `ctx`
  to a Go function.

## What Changes

- `client-navigation`: ADDED "A prefetch sends what its click would send": every
  trigger, the press included, sends the view's data request marked
  `X-Templstack-Prefetch: 1` for a route its view renders (after the view's
  module loads), a `GET` for any other, takes the answer on the click only when
  the frame and visitor are those on screen, and drops a `204` decline. REMOVED
  "Presses on routes the browser renders from a view" (a press fetched nothing
  there). MODIFIED "Prefetch requests are marked" (the data request is marked
  too), "A prefetch asks for the address its click asks for" (`POST` for a route
  with a view, scenarios corrected) and "A view's module loads after any server
  answer" (a link fetched ahead loads the module and sends the data request; the
  click on it is the browser's).
- `routing`: MODIFIED "A middleware tells a request sent ahead of a navigation":
  `ui.IsPrefetch` is true for a page data request with the header (a view
  navigation fetched ahead), never for another `POST`.
- `flash-messages`: MODIFIED "A page with a flash waiting is not fetched ahead":
  the data request is declined as the `GET` is.
- `page-views`: MODIFIED "The view navigation" (fetched ahead) and "The
  first-load check renders with the page's query" (the address the page was
  shown at, also when it is left while the module loads).
- `differential-test`: MODIFIED "Every page that navigates is navigated twice":
  the browser run waits for the target's own view module and fails without it;
  settling counts a fetch's end as a change and, after the interaction, waits
  the URL state write's delay.
- `url-state`: MODIFIED "A navigation that changes a render key keeps the page's
  State" (still behind the switch that is off): what no template writes is
  wrapped whatever its arguments and its children do not take the wrapping back;
  every structure of a template counts, with or without a header; a `Derived`
  is not given whole; only literals, constants and what is made of them are
  render-invariant; a statement, text, attribute or `templ.Raw` argument that
  renders a component or gives `ctx` or a component to a Go function is wrapped;
  `ui` functions that take components are wrapped only when what they are given
  varies. Scenarios for each, and for every form of control flow.

## Impact

`browser/prefetch.js`, `browser/navigateView.js`, `browser/navigatePage.js`,
`ui/navrequest.go`, `ui/flash.go`, `browser/blockPage.js`,
`internal/differ/driver.go`, `internal/differ/run.go`, `internal/differ/differ.go`,
`internal/templgen/statekeys.go`, `internal/templgen/statevary.go`,
`internal/templgen/blocknotfound.go`, `docs/navigation.md`, `docs/pageviews.md`,
`docs/middlewareruns.md`. No other change to the code: this change only writes
down what is built.
