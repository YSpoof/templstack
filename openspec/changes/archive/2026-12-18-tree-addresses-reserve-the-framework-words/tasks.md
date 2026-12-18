# Tasks

- [x] 1.1 Every address reserves `_form`, `_upload` and `X-Templstack-Data`; an open endpoint takes another site's request without them; an endpoint's answer keeps its own cache headers (`ui/uitest` `TestTreeReservesTheFrameworkWords`)
- [x] 1.2 A wrong method at a `POST` endpoint without middleware is 405 with `Allow: POST`, its function not run (`ui/uitest` `TestWrongMethodAtAnEndpointWithoutAChain`)
- [x] 1.3 `HEAD` and a lower-case method token at a guarded endpoint and page answer as a path that names no page (`ui/uitest` `TestOddMethodsBehindAGuard`, `TestGuardedPageAnswersAsNoPage`)
- [x] 1.4 A 3 MiB file reaches a form with a larger limit through a chain, whose middleware reads it whole or not (`ui/uitest` `TestFormUploadThroughAChain`)
- [x] 2.1 `templstackAnswer` falls back to the tree's not-found path (goldens)
