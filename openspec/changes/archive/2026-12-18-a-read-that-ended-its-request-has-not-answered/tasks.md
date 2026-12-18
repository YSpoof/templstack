# Tasks

- [x] 1.1 A chain that answers 503 once the read ended answers a page data request and a view navigation with its 503, whether the read waits on its context or answers at once (`ui` `TestBatchChainAnswersBeforeItsRead`: mode `ended`, arguments `wait`, `3`)
- [x] 1.2 A chain that answers 503 before its read runs answers both with its 503, the read giving nothing (`ui` `TestBatchChainAnswersBeforeItsRead`: mode `first`)
- [x] 1.3 The endpoint answers the chain's own 503 in both orders (`ui` `TestEndpointChainAnswersBeforeItsRead`)
- [x] 1.4 The late-write scenarios of the requirement hold as before (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`, `TestResourceChainWritesAfterNextRider`, `TestResourceEndpointBufferedChain`)
