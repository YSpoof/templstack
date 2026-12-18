# Tasks

- [x] 1.1 A guard at the root and at admin answers each kind of page request (document load, navigation in place, view navigation) with its directory's error page inside the layouts above, the admin layout absent for the root's refusal and that of a directory below admin absent for admin's, with the page marker, the guard's cookie, no page function or read run, and the answer of a page there failing with the status (`ui` `TestErrorPageFromMiddleware`)
- [x] 1.2 A page data request without navigation, a form post and an endpoint's chain get the plain status (`ui` `TestErrorPageWhereNoPageIsRead`)
- [x] 1.3 Behind no chain the root's error page renders; in no tree the plain status; without a request record, or with a status outside 400 to 599, a panic (`ui` `TestErrorPageBehindNoChain`)
- [x] 1.4 The status, a 5xx too, is neither logged nor told to the error hook (`ui` `TestErrorPageNotTold`)
- [x] 1.5 A chain of an old generated handler answers the plain status and logs once (`ui` `TestErrorPageOldChain`)
- [x] 1.6 The indirect form, a value a layout answers with `@ui.Fail(404)` and `ui.AnswerWithPage`, shows the error page in place on every kind of page request (`ui` `TestErrorPageIndirectForm`)
- [x] 2.1 The generator gives each chain its directory's error pages and the tree its root's (`internal/routes` `TestGolden`, `TestMiddlewareScenarios`, `TestMiddlewareMain`)
- [x] 2.2 A generated tree with a group that has middleware and a directory without runs it with the real ui (`internal/routes/handlertest` `TestErrorPageOfTheGuard`, `golden/realerrorpage`)
- [x] 3.1 The runtime shows an error page answering a view navigation in place, with no further request, and keeps the route's view (`browser` `navigate.viewErrorPage.test.mjs`)
