# Tasks

- [x] 1 The member `live` of a call's answer and a form's stay: the generation from before the reads, `omitzero` without a live rider (`ui` `TestResourceRideLiveGeneration`, `TestResourceRideLiveForm`)
- [x] 2 The generation is read before the reads and for the caller's audience; a failing audience leaves the resource out (`TestResourceRideLiveGenerationBeforeReads`, `TestResourceRideLiveAudience`)
- [x] 3 The shared table of valid and invalid answers (`TestResourceRideLiveSharedAnswers`; `browser/test/resource.ride.test.mjs`: "the member live of a mutation's answer is the shared table's"; `live.resource.test.mjs`: "a malformed member live fails the call and lands nothing")
- [x] 4 A rider holds the answer's generation: its frame asks nothing, a newer one asks once, a loss lists it (`live.resource.test.mjs`: "a rider with the generation of its frame...", "after a loss the page lists the rider's generation")
- [x] 5 The frame before the rider lands (`live.resource.test.mjs`: "the frame of the rider's generation before the rider lands: no request", "a frame newer than the rider's generation before it lands: the riders land, then one request")
- [x] 6 A refresh of the page's own wins over an older rider; a rider clears `Failed()`; a set the page stopped showing (`live.resource.test.mjs`: "a refresh of the page's own after the rider left wins over it...", "a rider clears Failed() as its own request would", "a rider for a set the page stopped showing")
- [x] 7 A frame waits for the mutation that rides its resource (`live.resource.test.mjs`: "a frame during a mutation with riders waits for its answer, then asks once", "a frame during a call that fails asks once, quietly, after it", "a frame after a mutation's riders landed asks once", "a form's submission holds a frame...")
- [x] 8 The clicking tab asks nothing, the other asks once (`examples/live_resource` `TestLiveResourceTwoTabs`, build tag `e2e`; `TestPageCarriesTheCount`)
- [x] 9 Documentation: `docs/resources.md`, `docs/singleflight.md`
