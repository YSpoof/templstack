# Tasks

- [x] 1.1 A failed answer sends the cookies a function of Once set and the session's deletion, none set outside it (`internal/render` `TestWriteFailedSendsTheKeptCookies`)
- [x] 1.2 A page render that fails answers 500 with the kept cookie only (`ui` `TestMiddlewareRunsFailedRenderCookies`)
- [x] 1.3 A resource endpoint whose chain answers 500 and a procedure that panics, after a kept refresh, carry the refresh's cookies only (`ui` `TestKeptCookiesOnAFailedAnswer`)
- [x] 1.4 A live connection whose every check fails after a kept refresh carries the refresh's cookies only (`ui` `TestKeptCookiesOnARefusedLiveConnect`)
- [x] 2.1 A call for its own key from inside `fn` panics, also through another key, and a later call runs `fn` again (`ui` `TestOncePerRequestSameKeyInsideFnPanics`, `TestOncePerRequestOwnKeyThroughAnother`; `internal/render` `TestOnceOwnKeyInsideFn`, `TestGoroutineID`)
- [x] 2.2 Two goroutines of one request wait for each other and get one value (`ui` `TestOncePerRequestTwoGoroutinesWait`)
