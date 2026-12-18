# Tasks

- [x] 1 `ui.Live` on a resource, its words and options (`TestLiveResourceWords`)
- [x] 2 `Invalidate` and `InvalidateFor` take a resource; the hub keys a resource apart from a shard of the same name, the rate rule and the Reconnect bound per key (`TestLiveResourceInvalidateApart`, `TestLiveResourceInvalidateFor`, `TestLiveResourceRatePerKey`, `TestLiveResourceReconnectBound`, `TestLiveResourceSplitKeys`)
- [x] 3 A resource that is not live, an `InvalidateFor` without an audience or with an empty one (`TestLiveResourceMisuse`)
- [x] 4 The connection body lists resources, the 64 names across shards, resources and events (`TestLiveResourceNameLimit`)
- [x] 5 The open frame, the names frame and the resource frame (`TestLiveResourceConnect`, `TestLiveResourceOpenFrameForm`, `TestLiveResourceNamesUpdate`, browser `live.names.test.mjs`: "the names frame of an update that lists resources has six elements")
- [x] 6 Who may listen: a refused resource is left out (`TestLiveResourceWhoMayListen`, `uitest.TestLiveResourceRefused`)
- [x] 7 A listed generation that is not the current one answers one frame (`TestLiveResourceStaleAtConnect`, `uitest.TestLiveResourceStale`)
- [x] 8 Audiences (`TestLiveResourceAudienceServe`, `uitest.TestLiveResource`)
- [x] 9 The generation in the table, read before the first run (`TestLiveResourceGenerationBeforeRuns`, `TestLiveResourceGenerationShardAnswer`, `TestLiveResourceGenerationViewNavigation`)
- [x] 10 The browser lists the resource at the table's generation and asks once, quietly, on a frame (browser `live.resource.test.mjs`: "the page lists a live resource at its table's generation; a frame asks once for the shown sets, quietly", "a failed refresh shows in Failed(), the values kept")
- [x] 11 A refresh under way and a mutation's rider (`live.resource.test.mjs`: "frames during a refresh under way ask once more, after it", "a frame during a mutation with riders: the newest request wins and none runs beside another", "a frame after a mutation's riders landed asks once")
- [x] 12 After a loss and on a hidden page (`live.resource.test.mjs`: "after a loss the page lists the generation of the last frame; a stale one is asked for once", "a hidden page holds no connection and asks nothing; shown, it lists what it holds")
- [x] 13 Only the page's own cache joins the connection (`live.resource.test.mjs`: "a cache that does not ask through the page's fetch never joins the connection")
- [x] 14 Kept layouts: the frame digest and the catch-up of a destination's generation (`TestFrameDigestLeavesLiveResourceOut`, browser `navigate.regionLiveResource.test.mjs`)
- [x] 15 Documentation: `docs/resources.md` "Live", example `examples/live_resource`
