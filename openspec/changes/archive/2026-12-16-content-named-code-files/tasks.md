# Tasks

- [x] 1.1 Serve `exprs-X.js` and `pages-X.js` in the runtime directory, the name compared with the file served: `ui/contentname_test.go`, `TestTreeContentNames`, `TestEntriesOutsideHandler`, `TestCodeRequest`, `TestCodeRequestSeenByMiddleware`, the race run of `TestContentNameUnderRegistration`
- [x] 1.2 Script element attributes, preload links, the runtime's loader: `TestContentNameHead`, `TestDigestsKeepContentNames`, `TestContentNamesInTheHead`, `browser/test/runtime.names.test.mjs`
- [x] 1.3 The worker's lists: `TestServiceWorkerBuildModule`, `TestServiceWorkerListsNewNames`, `TestTreeServiceWorker`, `TestServiceWorkerInTheBrowser`
- [x] 1.4 Chrome: `TestContentNamesInTheBrowser` (one request each on a first load, none on the second), `TestRuntimeDirectoryInTheBrowser`, `TestContentNamesOfAnOlderBuild`
- [x] 1.5 Docs: `docs/reference.md`, `docs/serviceworker.md`, `docs/security.md`, `docs/navigation.md`, `docs/trees.md`, `docs/middleware.md`, `docs/routing.md`; `openspec validate --all --strict`
