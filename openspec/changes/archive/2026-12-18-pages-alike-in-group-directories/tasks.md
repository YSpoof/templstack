# Tasks

- [x] 1.1 A group's page, a nested directory's page and a parameter directory's page under a 404 guard answer as a path that names no page, for every kind of request and flaw (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)
- [x] 1.2 The 405 and the 308 of a page run its own chain with the request's method, the page's pattern and its path values (`ui/uitest` `TestGuardedPageForAVisitor`, `internal/routes/handlertest` `TestMiddlewareHandler`)
- [x] 1.3 A form post in another spelling and the other form takes a 307 then a 308, method, body and query kept, the checks before the chain on the second hop (`ui/uitest` `TestFormPostThroughBothRedirects`)
- [x] 2.1 An endpoint under a 404 guard answers as nothing for every method and flaw, and a cross-site POST never reaches its function (`ui/uitest` `TestGuardedPageAnswersAsNoPage`, `TestGuardedPageForAVisitor`)
- [x] 3.1 A middleware that reads the body of any request to a page or a path that names no page is cut at 1 MiB; an endpoint's body is its own (`ui` `TestPageBodyBoundedBeforeTheChain`)
- [x] 4.1 `ui.ErrorPage` without a request record logs once at WARN (`ui` `TestErrorPageOutsideATreeWarnsOnce`)
