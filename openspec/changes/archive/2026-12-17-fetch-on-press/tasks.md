# Tasks

Tests are in `browser/test/navigate.press.test.mjs` unless named otherwise.

- [x] 1 The press fetches once as a prefetch and the click uses it (`a press fetches the page once, as a prefetch, and the click uses it`, `a pen's press fetches ahead too`)
- [x] 2 A press without a click, and a press on a link fetched ahead (`a press without a click leaves one page fetched ahead, which a later click uses`, `a press on a link fetched ahead by hover fetches nothing new`)
- [x] 3 What never fetches: modifiers, other buttons, touch, links not followed in place, the current URL (`a press with a modifier key or another button, a touch, and links not followed in place fetch nothing`)
- [x] 4 `off`, `data-templstack-reload`, save-data (`data-templstack-preload off and data-templstack-reload on the link or an ancestor: a press fetches nothing`, `a press fetches nothing when the visitor asked to save data`)
- [x] 5 Touch fetches only for a marked link (`a touch start fetches ahead only for a link marked hover or visible`)
- [x] 6 A route with a view: a press fetches nothing, hover and visible do (`a press on a link whose route has a view fetches nothing: the click sends the page data request`, `a press on a link marked hover whose route has a view, not hovered yet, fetches nothing: the click sends the page data request`, `a link marked hover whose route has a view is fetched once on hover, and the click uses it`, same for `visible`)
- [x] 7 A mutation between press and click, a server decline (`a mutation between press and click: the click fetches again`, `a press the server declines: the click fetches the page`)
- [x] 8 The triggers of each value, the press among them (`prefetch.test.mjs`: "values resolve and trigger as the shared table says" over `testdata/preload.json`; `navigate.test.mjs`: "a link followed in place is fetched ahead unless its preload is off")
- [x] 9 A press makes room among `visible` prefetches (`prefetch.test.mjs`: "a press aborts the older of two visible prefetches, also for a link without preload")
- [x] 10 Documentation: `docs/navigation.md` "Prefetch"
