# Tasks

- [x] 1 `ShowingResources` sends the sets with a call; `Carried` decodes the item (`uitest.TestCarriedCall`)
- [x] 2 A resource the function did not refresh carries nothing; the placements and the sets travel together; a client without sets sends none (`TestCarriedNotRefreshed`)
- [x] 3 A resource's own status rides as its item (`TestCarriedItemStatus`)
- [x] 4 Nothing rides on a failure, a redirect or a page refresh (`TestCarriedNothingRides`)
- [x] 5 A submission in place carries the sets and the stay carries the items (`TestCarriedSubmit`)
- [x] 6 The refusals of `ShowingResources` and `Carried`, before any request (`TestShowingResourcesRefused`)
- [x] 7 `Live` lists resources, `Listening` and `ListeningAt`, `Resources()`, the resource frame, a stale generation (`TestLiveResource`, `TestLiveResourceStale`)
- [x] 8 A refused resource is left out (`TestLiveResourceRefused`)
- [x] 9 The refusals of `Live` (`TestLiveResourceRefusedListing`)
- [x] 10 Documentation: `docs/testing.md` "Live connections", "Resources"
