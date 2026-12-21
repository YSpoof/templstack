## MODIFIED Requirements

### Requirement: Every page that navigates is navigated twice
For each page of an example tree's list (`differ.Tree.Pages`, the pages
`templstack generate -explain` calls `SSR+CSR`), the test SHALL navigate to it in
headless Chrome in two runs, each from a fresh server process of the tree: one
with `ui.ServerNavigation(true)` (the server renders) and one with
`ui.ServerNavigation(false)` (the browser renders the page's view). Each run
SHALL load a start page as a document, navigate in place to the page, go back
to the start page and navigate to the page again, in both modes alike (the first
navigation to a route only loads its view module), and measure the last
navigation. The start page SHALL be a page of the page's frame digest that links
to it, else one of the same frame to which the driver adds a link, else the page
itself with a query no view reads. A page for which no start page exists SHALL fail the test unless its entry in the list gives a `Skip` (see `A page that cannot be compared fails unless its entry says why`). The page's address SHALL be the page's `URL` when it
has one, else its pattern when it has no parameters, else the first page of the
scout's crawl (the pages the tree's links and redirects lead to, at most 80)
that pattern decides; a page with none SHALL fail as a page that cannot be compared, asking for a `URL`.
The server run's navigation SHALL be rendered by `server` and the browser run's
by `browser`, with the same swap; a browser run rendered by the server, or one
the development check reports as different, SHALL be a difference.
The browser run of a page that has a view in `pages.js` SHALL wait, after the
warm-up navigation, for the module of that view (its name in `views`), at once
when it was fetched already (a link of the start page to the route loads it
when the view navigation is made), at most 5 seconds; a browser run whose view
module does not load SHALL fail, naming the module and the page. A run SHALL
count as settled only when no fetch is in flight and for 250 ms neither the
document has changed nor a fetch has ended (the page reads and shows an answer
after its fetch resolved), after 6 seconds at the latest; after the
interaction it SHALL also wait out the delay with which the runtime writes the
URL state the interaction changed (`queryWriteDelay` of `urlState.js`) and 200
ms more, so that the address is read after the write.

#### Scenario: A tree whose pages are equal
- **WHEN** `TEMPLSTACK_DIFF=1` and the test of the tree `slash` runs, its list holding `/posts`, `/posts/{id}` and `/{$}`
- **THEN** each page is navigated in both runs, and no difference is reported (`examples/slash` `TestDifferSlash`)

#### Scenario: The trees that always run
- **WHEN** `TEMPLSTACK_DIFF` is not `1`
- **THEN** the trees `rules`, `prefetch` and `shared_funcs` run (`examples/rules`, `examples/prefetch`, `examples/shared_funcs` `TestDiffer*`), every other tree skips with `runs with TEMPLSTACK_DIFF=1`
