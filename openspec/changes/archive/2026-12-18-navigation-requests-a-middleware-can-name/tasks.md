# Tasks

- [x] 1.1 `IsDataRequest` and `IsViewNavigation` for a document load, a `GET` navigation, a page data request, a view navigation, a navigation without a frame, in the page's chain and a resource's; false for a form submission and a procedure call (`ui` `TestIsDataRequestAndViewNavigation`)
- [x] 2.1 A view navigation whose page chain calls `AnswerWithPage` is answered with the whole page, equal to the `GET` navigation's, with the fallback's headers, the page function and each read run once, the reads seeing the page chain's context (`ui` `TestAnswerWithPage`)
- [x] 2.2 `AnswerWithPage` does nothing on a `GET` navigation, a page data request, a resource's endpoint, or from a resource's chain (`ui` `TestAnswerWithPageElsewhere`)
- [x] 3.1 The abort hook is answered 204 whatever `Abort` does, the `Abort` of every later token still runs, nothing is logged (`ui` `TestDirectAbortAnswersNoContent`)
- [x] 4 Docs: what a guard answers a navigation in place, the abort hook (`docs/`)
