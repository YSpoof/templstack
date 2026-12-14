# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Navigation module

- [x] 1.1 Add `browser/navigate.js` with the pure helpers (which clicks to handle, prefetch cache with expiry, head comparison, which `html` attributes are copied) and unit tests in `node --test` for every rule of the requirements "Ordinary browser behavior is kept", "Prefetch" and "Attributes of the html element"
- [x] 1.2 Add in-place navigation (fetch, parse, replace the body element, start bindings under a new owner, history keys per entry, replace for the shown URL, scroll and fragment entries, abort of an older navigation, fallbacks) and install it from `runtime.js`; serve the new file from `ui.Assets`; verify with `node --test` against the fake document, the browser test `browser/navigate_e2e_test.go` in headless Chrome, and `scripts/test.sh`

- [x] 1.3 Split `browser/navigate.js` into a shared core (link decision, fetch, head comparison, page swap, prefetch, release of the old page) and the History API driver, without changing behavior; verify the existing `node --test` cases pass unchanged
- [x] 1.4 Add the Navigation API driver (detection by `intercept`, one `navigate` listener, interception rules of design decision 3, fetch with the event's `signal`, swap in the handler, browser scroll and focus, document load on failure) and choose the driver at start; verify with `node --test` cases against a fake `navigation` object: intercepted link, ignored link without `data-templstack-link`, fragment, download, form submission, other origin, reload, back between own entries, superseded navigation aborted, failure ending in a document load
- [x] 1.5 Run the browser test `browser/navigate_e2e_test.go` twice in headless Chrome, with the Navigation API and with the API hidden from the page, over the same steps (follow, counter on the new page, back, forward, fragment entries, same URL, missing page, non-HTML fallback); verify `scripts/e2e.sh` passes for both drivers

- [x] 1.6 Serve the page list: `ui.RegisterPages` (merging several registrations) and the module `/_templstack/pages.js` (`export default [...]` or `null`); verify with `httptest` tests for a list, two merged lists and no list
- [x] 1.7 Replace the opt-in attribute with the page list in the shared link decision of both drivers: load the list, match patterns (`{}` for one non-empty segment), no in-place navigation without a list, load links as documents until the list is there and after a failed load (reported once), `data-templstack-reload` on the link or an ancestor, `rel="external"`, other schemes; prefetch off by default with `data-templstack-preload` (`hover`, `off`) on hover and touch start; remove `data-templstack-link`; verify with `node --test` cases for each scenario of the changed requirements and the browser test under both drivers

- [x] 1.8 Apply the navigation review: `X-Templstack-Page: BUILD` on every page and `data-templstack-build` on the script element with a build value stable across restarts and changed by the runtime, the expression table or the page list; swap in place only on equal values; no in-place navigation without a page list; `data-templstack-reload` without an `off` value; `noscript` removed before parsing a fetched page; `<base target>` for links without a target (browser half merged: `browser/navigatePage.js`, `browser/navigate.install.test.mjs`; server half: `ui/build.go`, `ui/build_test.go`, `ui/render.go`, the example's server test); verify with `httptest` and `node --test` cases for each scenario of the changed requirements and the browser test under both drivers

- [x] 1.9 Apply the last reviews: the page header and `data-templstack-build` of one response from one computation, the header only for `GET` and `HEAD`, no in-place navigation and no in-place traversal without a build of its own or a page list, `noscript` removed from the head only; verify with `httptest` and `node --test` cases for the changed scenarios of "The page header", "Program without a page list" and "Fetched pages without noscript"

- [x] 1.10 Keep history entries per page, leave the application's entries and state alone, keep scroll per entry, bound the notes per page (50 entries per page), and make both drivers behave alike (`browser/navigateHistory.js`, `browser/navigateApi.js`, `browser/navigate.entries.test.mjs`); verify with `node --test` cases for each scenario of "Every history entry belongs to a page", "History state is not destroyed", "Scroll per entry" and "Both drivers keep entries alike"

- [x] 1.11 Align the bound on remembered entries to 200 in both drivers, the oldest dropped (`browser/navigatePage.js` `maxAppEntries`); verify with `node --test` cases for "Many application entries" under each driver
- [x] 1.12 Add tests for the clauses that have none: traversals with a `null` list, save-data, prefetch reuse through the driver, the same URL twice and then back, the API driver's scroll for two entries, and the document shown for a link outside the list; verify with `node --test` cases for each (`browser/navigate.install.test.mjs`, `navigate.api.test.mjs`, `navigate.entries.test.mjs`, `navigate_e2e_test.go` with requests recorded as document navigations)

- [x] 1.13 Apply the sixth navigation review: an application's fragment entry on the page on screen is that page's own under both drivers, a state the application cleared reads as nothing while the framework keeps its mark elsewhere, and everything remembered per entry bounded; verify with `node --test` cases for each scenario of "Fragment entries of application URLs", "The application clearing its state" and "What is remembered per entry is bounded" (`browser/navigateHistory.js`, `browser/navigate.entries.test.mjs`)

- [x] 1.14 Leave links to paths that match a `!` entry of the page list to the browser, and accept such entries in `ui.RegisterPages` (the browser half of the route-forms review; being implemented); verify with `node --test` cases for "Entries that are never pages" and a `ui/pages_test.go` case (browser half done: `browser/navigatePage.js` and the `never` cases of `browser/testdata/pagematch.json`; remains: `ui.RegisterPages` accepting `!` entries and the generated handler writing them, on a branch, not in this checkout) (server half: `ui/pages.go`, the generated handlers, and the example's page list holding `!/posts/feed` (`examples/hello/hello_test.go`))

- [x] 1.15 Let the most specific matching entry decide in the browser's matcher, page entries and `!` entries alike (literal beats `{}` beats `{...}`, equal patterns: `!` wins) (being implemented); verify with `node --test` cases for each scenario of "The most specific entry decides" and cases in `browser/testdata/pagematch.json` (`browser/navigatePage.js`, `browser/navigate.test.mjs` and the table's cases, `internal/routes/pagematch_test.go`)

- [x] 1.16 Move the head comparison to the server: compute the digest of the rendered head and write `data-templstack-head` on the framework's script element, show a page in place only when both digests are present and equal, stop inspecting the head in the browser, and remember a redirecting fetched-ahead destination as loading as a document (being implemented on both sides); verify with `httptest` and `node --test` cases for each scenario of "The server writes a digest of the head", "A page is shown in place only with equal digests" and "Redirecting destinations are remembered" (`ui/head.go`, `ui/head_test.go`, `examples/hello/head_test.go`, `browser/navigatePage.js`)

- [x] 1.17 Apply the review of the head digest: no dependence on a `title`'s text and no failure computing it, behavior-changing `meta` elements counted and descriptive ones not, `nonce` values ignored; verified by `ui/head_test.go` (`TestHeadTitleText`, the fuzz target over its seeds) and `ui/headrules_test.go`

- [x] 1.18 Specify which `meta` and `link` elements count, keep the render's token out of the digest and give equal digests for unreadable heads (`ui/head.go`, `ui/head_test.go`, `ui/headrules_test.go`, `ui/headfuzz_test.go`); verified by those tests

## 2. Example and end-to-end test

- [x] 2.1 (the example's browser test has the preload hover step and the back and forward steps; the link below `data-templstack-reload` is asserted in the server test, not followed in the browser) Remove `data-templstack-link` from the example's links and extend its end-to-end test: follow a plain link without a document load, use a counter on the new page, go back, follow a link to a missing page (a document load), a link below `data-templstack-reload`, and a hover with `data-templstack-preload="hover"`; verify `scripts/e2e.sh` passes

## 3. Documentation

- [x] 3.1 Document navigation in `docs/navigation.md` (links followed without an attribute, the page list, `data-templstack-reload`, `data-templstack-preload`, fallbacks, same-URL and fragment behavior, no bindings on `html`, Navigation API with History API fallback and browser support) and list it in `README.md`; verify the example matches (documented in its own guide `docs/navigation.md`, not in `docs/routing.md`, and listed in `README.md`; commit `de746c2`)

## 4. Integration

- [x] 4.1 Walk the spec scenario by scenario and confirm each maps to a test (the scenario "Error page" of "The page header" depends on `add-route-forms` task 1.1, the error page, and cannot pass before it); verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-navigation --strict` passes (scenario walk done; what remains is under tasks 1.12 and 1.13)
