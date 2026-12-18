# Tasks

- [x] 1.1 `templstack:content` of cause `shard` carries `name` and `instance` of the shard, and nothing else beside `cause` and `elements`: `browser/test/contentEvent.causes.test.mjs` ("shard: templstack:content of cause shard names the shard and its instance, as templstack:shard does")
- [x] 1.2 A shard listener that nests an element: the content event lists the outer ones: `browser/test/contentEvent.listed.test.mjs` (the first test)
- [x] 1.3 A navigate listener that nests an element of the region: `contentEvent.listed.test.mjs` (the second test)
- [x] 1.4 `ready` lists the body alone: `contentEvent.listed.test.mjs` (the third test)
- [x] 1.5 An element given twice, and one inside another, is listed once or not: `contentEvent.listed.test.mjs` (the fourth test)
- [x] 2.1 A seed relayed inside another package, three components deep, and across two packages, makes no warning; a relay that shows the value warns: `internal/templgen` `TestStaleDeclarationsNestedInOtherPackage` (`testdata/staledeclnested`)
- [x] 2.2 The package `Source` checked has the imported one's directory, `Source` of it answers as for the imported one, `Provide` drops it: `internal/gosrc` `TestSourceOwnPackage`
- [x] 2.3 A variadic component's parameter warns, a hand-written Go component stops the block first, a relay that shows the value warns: `internal/templgen` `TestStaleDeclarationsCallees` (`testdata/staledeclcallees`)
- [x] 3.1 Fields read two components deep in another package count as read, only `Extra` warns; a shard placed through two components of another package is in the view: `internal/templgen` `TestNestedCallee`
- [x] 4.1 A client with a public and a guarded request, in either order, does not fail: `ui/uitest` `TestPastGuardsEndChecksTheClientNotEachRequest`
- [x] 4.2 A client without requests does not fail: `TestPastGuardsEndWithoutRequests`
- [x] 4.3 A client used only for a live connection does not fail: `TestPastGuardsEndWithOnlyALiveConnection`
- [x] 5.1 `openspec validate --all --strict`
