# Tasks

## 1. A refused prefetch decides nothing about its route

- [x] 1.1 A prefetch answered `429`, `503` or `200` without the build is dropped, the click sends its own request and the browser renders, the route is not marked failed (`browser/test/prefetch.viewRefused.test.mjs`: `a prefetch answered 429 marks nothing: ...`, `... 503 ...`, `... 200 without the build ...`)
- [x] 1.2 A click answered the same way sends the route to the server, as before (`browser/test/prefetch.viewRefused.test.mjs`: `a click answered 429 sends the route to the server, as before`, `503`, `200 without the build`)
- [x] 1.3 A prefetch whose request fails on the network is dropped the same way (`browser/navigateView.js` `post`: no test of its own)

## 2. A prefetch decides again once its view's module loaded

- [x] 2.1 The region gone while the module loads: the prefetch is dropped, the click is a server navigation in place, no document load (`browser/test/prefetch.viewRefused.test.mjs`: `the region gone while the view's module loads: nothing is fetched ahead, the click goes to the server in place`)
- [x] 2.2 The route no longer that view's after the load is dropped the same way (`browser/navigateView.js` `ahead`: no test of its own)

## 3. A navigation claims what was fetched ahead for it

- [x] 3.1 A press and its click in one turn, and while the module loads, send one data request and the browser renders (`browser/test/prefetch.viewPress.test.mjs`: `a press and its click in one turn on a page the browser renders: ...`, `a press and its click while the view's module loads: ...`)
- [x] 3.2 A press, then its click on a page whose leave handler calls a procedure, under both drivers, the request answered or not at the click: one request for the page (`browser/test/prefetch.viewPress.test.mjs`: `history: a press, then its click on a page whose leave handler calls a procedure: ...`, `api: ...`, each with `, unanswered at the click`)
- [x] 3.3 Leave work first drops the claim: the copy fetched ahead is not used, the destination is requested again after the save (`browser/test/navigate.leavefirst.test.mjs`: `history: a prefetched copy is dropped and the destination requested again after the save`, `api: ...`)
- [x] 3.4 In Chrome a press and its release with no gap send one marked `POST`, five times (`internal/browsercases` `TestPressAndReleaseTakeThePrefetch`)
- [x] 3.5 The claim is dropped when the navigation ends; a claimed prefetch keeps its slot and its time (no test of its own: `browser/prefetch.js` `claim`, `release`, `taken`; `browser/navigatePage.js` `begin`, `end`)

## 4. The Chrome suites that follow the prefetch rule

- [x] 4.1 A real press renders the first navigation to a page in the browser (`examples/universal` `TestPagesTheBrowserRenders`, `TestLeaveGuardOfABrowserRenderedPage`; `examples/files` `TestFileURLsAfterBrowserNavigation`; `internal/browsercases` `TestPageHooksOfABrowserRenderedPage`)
- [x] 4.2 A click by script is the server's until the module loads, the browser's after (`examples/universal` `TestScriptClickIsTheServersUntilTheModuleLoads`; `internal/browsercases` `TestRawHTMLOfABrowserRenderedPage`)
- [x] 4.3 The early press of the example `slash` is the server's, the next navigation the browser's (`examples/slash` `TestSlashEarlyPressLoadsTheView`)
- [x] 4.4 `examples/page_modes` `TestDefaultPagesInTheBrowser`: comment only, no requirement of its own

## 5. A time-driven known difference may come out equal

- [x] 5.1 An entry marked `sometimes` passes equal and when it differs in what it reads, fails beyond it; a strict entry still fails equal; the report rows (`internal/differ` `TestDifferTimeDrivenEntry`)
- [x] 5.2 Only `streams /{$}`, `runtime_events /{$}` and `shard_options /{$}` are time-driven (`internal/differ` `TestKnownTimeDrivenEntries`)

