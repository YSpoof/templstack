# Tasks

## 1. A page that ends in Fail

- [x] 1.1 A view navigation to a page that ends in `Fail(404)` or `Fail(403)` answers the error page in place under every `Accept`, as a navigation in place does, the differences being `Cache-Control`, `Vary` and `X-Templstack-Page` (`ui` `TestViewNavigationToFailAnswersAsNavigation`)
- [x] 1.2 A view navigation to `Fail(404)` answers as a path that names no page (`TestViewNavigationToFailAnswersAsNavigation`)
- [x] 1.3 A bare data request to such a page answers 200 as JSON, `no-store`, with no error page (`ui` `TestBareDataRequestToFailAnswersItems`)

## 2. A literal nil as a shard argument

- [x] 2.1 A literal `nil` for an optional parameter writes `null`, byte for byte the typed nil's word, and the shard's request answers the placement's content (`ui` `TestShardLiteralNil`)

## 3. A snapshot of an optional value

- [x] 3.1 The entries of a nil and a set `*string`, `*bool`, `*int` and `*float64` write the optional descriptor, decode back equal, and differ from the plain descriptors (`rx` `TestSnapshotOptionalValues`)
- [x] 3.2 The browser stores a nil optional as `[descriptor, null]` and restores it as `null`; a set value as its scalar, restored equal; each store replaces the record; a signal moved off its initial is not overwritten (`browser/test/snapshot.optional.test.mjs`, on the integration branch, not on this one: the tests `?t: null is stored and restored as null`, `...: a nil initial stays null across a restore of null`, `...: a set value is stored and restored`, `...: set then null, and null then set, across stores of one entry`, `...: a value moved off its initial is not overwritten, null or not`, for `?t`, `?b`, `?i` and `?f`)
- [x] 3.3 An entry of another descriptor or that does not decode is left out alone, the page's other keys restored; a plain declaration takes no `null`; a plain record and an optional declaration do not read each other (`browser/test/snapshot.optional.test.mjs`: `...: a record entry of another descriptor or form is left out alone`, `...: a plain declaration is not restored from null`, `a record of the plain kind is not read by the optional declaration, nor the reverse`)

## 4. Docs

- [x] 4.1 `docs/navigation.md` says a link fetched ahead once visible is a link of the page's own tree, a shadow tree's links being fetched ahead on hover, press, touch and focus: no requirement, no test of its own (read against `browser/prefetch.js`)
