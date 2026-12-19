# Tasks

- [x] 1.1 A cross-site `POST`, `PUT`, `DELETE` or `PATCH` (`Sec-Fetch-Site` cross-site or same-site, or a foreign `Origin` without it) to an endpoint, a page, a path that names no page and a form post address, under a guard and not, signed in or not, answers the same 403 with no middleware run and no `Set-Cookie` (`ui/uitest` `TestCrossSiteReachesNoChain`)
- [x] 1.2 A same-origin request, one without `Sec-Fetch-Site` and `Origin`, and a safe method from another site reach the chain (`ui/uitest` `TestSameOriginReachesTheChain`)
- [x] 1.3 An open endpoint takes another site's `POST` through its chain (`ui/uitest` `TestOpenEndpointTakesOtherSites`)
- [x] 1.4 A trusted origin passes the check before the chain (`ui/uitest` `TestTrustedOriginReachesTheChain`)
- [x] 1.5 The cross-site rows of the alike tables expect the 403 before the chain, the stand-in support of the generator's tests too (`ui/uitest` `TestGuardedPageForAVisitor`, `TestPredicatesWrappedAroundTheHandler`, `internal/routes/handlertest` `TestMiddlewareHandler`)
- [x] 2.1 Under a guard that redirects and one that answers 401, a page, its other form, a parameter directory's page and an endpoint answer every kind of request as a path that names no page (`ui/uitest` `TestGuardedPageAnswersAsNoPage`, `TestRedirectingGuardAnswersAViewNavigation`)
- [x] 3.1 `docs/securityanswers.md` What stays yours, `docs/middleware.md`
