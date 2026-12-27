## 1. A context the server ended is answered 503

Cases are in `ui` `cancelledchain_test.go` and `wrappercontext_test.go`.

- [x] 1.1 A page whose render fails answers 503 with the chain's cookie (`TestChainEndsItsContextAnswered`: `inline_render`)
- [x] 1.2 A resource read answers 503 at the endpoint, in a page data request and in a view navigation (`TestChainEndsItsContextAnswered`: `endpoint`, `page_data_request`, `view_navigation`)
- [x] 1.3 A direct stream before its first frame answers 503 (`TestChainEndsItsContextAnswered`: `stream`)
- [x] 1.4 A client that went away is answered nothing, also behind such a chain (`TestChainEndsItsContextClientGone`)
- [x] 1.5 A wrapper's cancelled parent and passed deadline answer as before (`TestWrapperCancelledParent`, `TestWrapperDeadlinePassed`)

- [x] 1.6 The 503 is `no-store` whatever the chain set; a cancel is warned once, a deadline not (`TestChainEndsItsContextAnswered`)
- [x] 1.7 A riding read whose chain cancels is left out with no warning (`TestChainEndsItsContextOfARider`)
- [x] 1.8 What an unbuffered chain writes after the 503 does not change its status (`TestChainAnswersAfterItsCancel`)

## 2. Docs

- [x] 2.1 `docs/serveranswers.md`: no test, read against the code
