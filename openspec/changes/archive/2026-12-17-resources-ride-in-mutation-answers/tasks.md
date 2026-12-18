# Tasks

- [x] 1 `ui.Refreshes` takes shards and resources; the declared names, the refusals, the payload entry and the form marker (`TestRefreshesInPayload`, `TestRefreshesRefused`, `TestFormRefMarkerWithRefreshes`, browser `singleflight.declare.test.mjs`, `TestSharedSingleFlight`)
- [x] 2 The browser sends the shown sets with a call and the pair `_resources` with a submission, at most 32 (`browser/test/resource.ride.test.mjs`: "a call sends the shown sets and its answer fills the cache: no resource request", "sets beyond the bound are asked for after the answer", "a submission carries _resources and its stay fills the cache"; `TestDecodePairsShards`)
- [x] 3 The server checks the reads before the function runs (`TestResourceRideBound`, the form refusals of `TestResourceRideForm`)
- [x] 4 A declared resource rides when the function refreshes it (`TestResourceRide`, `TestResourceRideNotRefreshed`)
- [x] 5 Each read runs as its endpoint would, behind its chain (`TestResourceRide`, `TestResourceRideBehindItsChain`, `TestResourceRidePanickingChain`, `TestResourceRideRedirectedSet`, `TestResourceRideSeesTheMutationsCookies`, `TestResourceRideCancelled`)
- [x] 6 The answer form for a call and for a stay, shards and resources together, a page mounted by hand (`TestResourceRideWithShards`, `TestResourceRideForm`)
- [x] 7 Nothing rides in an answer that is not a plain success (`TestResourceRideNothingCarried`, `TestResourceRideForm`)
- [x] 8 The browser lands the items before the code after the call goes on (`browser/test/resource.ride.test.mjs`: "the code after the call reads the carried value without a request", "a set the answer does not carry is asked for after it", "a failing item sets Failed and keeps the value", "an item of a resource the answer does not name lands nothing", "a failed call lands nothing and asks nothing", "a shard answer sent before the call does not replace the carried value", "a refresh made while the call is under way wins over the carried value")
- [x] 9 Documentation: `docs/singleflight.md`, `docs/resources.md`
