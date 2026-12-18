# Tasks

- [x] 1.1 One middleware run alone on a routed request of each kind (document load, navigation, view navigation, page data, form, resource, call): the kind helpers, the viewer handed on, the cookie in the answer: `ui/uitest` `TestOneMiddlewareEveryKind` (`onemiddleware_test.go`)
- [x] 1.2 `AnswerWithPage` makes a whole page; a page data request runs the stand-in twice and `OncePerRequest` once: `TestOneMiddlewareViewNavigationAndOnce`
- [x] 1.3 `ErrorPage` from the stand-in: the page of the innermost directory, the plain 404 behind an endpoint, nothing handed on: `TestOneMiddlewareErrorPage`
- [x] 2.1 A client past the guards whose requests ran no chain fails the test at its end; a refused request, or one behind a chain, does not; each call alone: `TestPastGuardsBehindNoChain` (`pastguardsnochain_test.go`)
- [x] 3.1 `DirectHook` bodies, map, struct and pointer: `TestDirectHookBodyEncoding`; an unencodable body: `TestDirectHookBodyUnencodable` (`directhookmore_test.go`)
- [x] 3.2 `DirectHook` to a page that does not exist and a form that is no upload: `TestDirectHookOtherTargets`; copies and the other origin: `TestDirectHookCopies`
- [x] 4.1 The ARIA literal: values that warn and do not, nested and passed on, a map converted: `internal/templgen` `TestAriaStateLiteralValues` (`ariastatesexpr_test.go`)
- [x] 5.1 `ErrorPage` called by two middleware of one chain, again and at once: `ui` `TestErrorPageCalledByTwoMiddleware` (`errorpagechain_test.go`)
- [x] 6.1 `docs/testing.md`; `openspec validate --all --strict`
