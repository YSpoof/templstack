# Tasks

- [x] 1.1 A form post and a page data request to an endpoint keep the `Cache-Control` the middleware sets (`no-store`, `private, max-age=60`) or the endpoint sets, and get none when neither sets one (`ui/uitest` `TestEndpointKeepsTheCacheItsChainSets`); the alike rows under 404, redirect and 401 guards stay equal (`TestGuardedPageAnswersAsNoPage`)
- [x] 2.1 A trusted origin's cross-site request reaches a protected and an open endpoint, and gets 403 before any chain at a page, a path that names no page, a method an endpoint does not take, a form post and a procedure call; a guarded page and a path that names none answer it alike (`ui/uitest` `TestTrustedOriginReachesOnlyEndpoints`)
- [x] 3.1 A page data request without the navigate header, or with it and no frame header, gets the submission's redirect answer behind a redirecting guard at a page and at a path that names no page alike (`ui/uitest` `TestRedirectingGuardAnswersADataRequest`)
