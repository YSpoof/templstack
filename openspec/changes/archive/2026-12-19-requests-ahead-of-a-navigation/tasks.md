# Tasks

- [x] 1.1 The combination table: a document load, a `GET` navigation, the runtime's prefetch (`GET` and `HEAD`), a prefetch header without `X-Templstack-Navigate`, the browser's prefetch (`GET` and `HEAD`), its prerender, a browser prefetch of a navigation, another purpose and the older `Purpose` header, each with the four predicates (`ui` `TestIsPrefetch`)
- [x] 1.2 A view navigation, with or without the prefetch headers, is `IsDataRequest` and `IsViewNavigation` alone, never a prefetch (`ui` `TestIsPrefetch`)
- [x] 1.3 The name is exported (`ui` `TestExportedNames`, `ui/exported_test.go`)
- [x] 2.1 The runtime sends `X-Templstack-Prefetch: 1` with a page it fetches ahead, and the click uses that answer without a second request (`browser/test/navigate.press.test.mjs` "a press fetches the page once, as a prefetch, and the click uses it"; `browser/test/navigate.prefetch.test.mjs` "a hover prefetch is used by the click")
- [x] 2.2 A page fetched ahead is used within its 30 seconds and fetched again after them (`browser/test/navigate.prefetch.test.mjs`)
