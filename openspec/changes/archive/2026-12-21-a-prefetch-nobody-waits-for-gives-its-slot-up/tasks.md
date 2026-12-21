# Tasks

## 1. A released claim gives its prefetch up

- [x] 1.1 A claim released without a take aborts the prefetch (`browser/test/prefetch.viewClaim.test.mjs`: `a claim released without a take gives the prefetch back to the stall rule: given up after 30 seconds`)
- [x] 1.2 It does so at once, freeing the slot for a waiting prefetch (`browser/test/prefetch.takenHang.test.mjs`: `a claim released without a take is aborted at once: nothing can take it, and the waiting prefetch starts`)
- [x] 1.3 A claimed prefetch is not aborted at the cache's lifetime, one released after it is aborted at the release (`browser/test/prefetch.takenHang.test.mjs`: `a claimed prefetch released after the cache's lifetime gives its slot up`)
- [x] 1.4 A press makes room by a released claim and not by a claimed one (`browser/test/prefetch.claimRoom.test.mjs`: `a press does not take the slot of a prefetch a navigation claimed`, `a press makes room by aborting a prefetch whose claim was released without a take`)
- [x] 1.5 A claim of a navigation that ended, taken by the next, is not aborted (`browser/test/prefetch.takenHang.test.mjs`: `a prefetch only claimed by a navigation that ended stays for the next one, which gets its answer`)

## 2. A taken prefetch lives as long as its navigation waits

- [x] 2.1 Aborted when the navigation's signal aborts, its slot free at once (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch that never answers is aborted when its navigation is superseded, and the waiting prefetch starts`, `once the navigations that took every slot ended, a hover still fetches`)
- [x] 2.2 Aborted at the take when the signal is already aborted (`browser/test/prefetch.takenHang.test.mjs`: `a navigation that already ended takes nothing it would keep running`)
- [x] 2.3 Not aborted at the cache's lifetime while the navigation waits (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch is not aborted at the cache's lifetime while its navigation waits`)
- [x] 2.4 A navigation aborts only what it took (`browser/test/prefetch.takenHang.test.mjs`: `a navigation that ends aborts only the prefetch it took: the next navigation's stays`)
- [x] 2.5 A declined prefetch of a navigation that ended is not fetched again (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch given up as declined once its navigation ended is not fetched again`)

## 3. Archive

- [x] 3.1 The change is archived and every spec validates (`openspec validate --all`)
