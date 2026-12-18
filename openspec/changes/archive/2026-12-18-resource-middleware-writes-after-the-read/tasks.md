# Tasks

- [x] 1.1 On the endpoint, what the chain writes after the items went through its writer is dropped and logged once; the answer is 200 with the items alone, also for several sets (`ui` `TestResourceChainWritesAfterNextEndpoint`: `status`, `body`, `both`, `several sets`)
- [x] 1.2 In a page data request, the late status or body is dropped and logged once, whichever read comes first (`ui` `TestResourceChainWritesAfterNextPageData`: `status`, `body`, `both`, `the other read first`; `TestLateWriteDroppedInBatch`)
- [x] 1.3 In a view navigation, the frame document is answered alone with 200 (`ui` `TestResourceChainWritesAfterNextViewNavigation`; `TestLateWriteDroppedInBatch`)
- [x] 1.4 For a read that rides in a mutation's answer, the late write is dropped and logged once and the read rides (`ui` `TestResourceChainWritesAfterNextRider`)
- [x] 1.5 Header lines go out: one added before `next` on every path, one added after `next` in a batch only (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `before`, `after`)
- [x] 1.6 A wrapper's `Set-Cookie` in `Write` goes out at the endpoint and not in a batch (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`: `hook`)
- [x] 1.7 A chain that answers without `next` answers the whole request, and a read that redirects keeps its redirect answer (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `unchanged`)
- [x] 1.8 The drop is logged, never told to the error hook (`ui` `lateServer.checkLog`, used by every test above)
- [x] 1.9 A chain that buffers the endpoint's answer and sends it after `next` still answers the items, nothing dropped or logged (`ui` `TestResourceEndpointBufferedChain`)
