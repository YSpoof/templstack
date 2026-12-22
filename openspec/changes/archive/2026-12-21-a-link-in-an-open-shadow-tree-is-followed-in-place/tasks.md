# Tasks

All tests are in `browser/test/navigate.shadowLink.test.mjs`; `column` is `history`, `api` (Navigation API with precommit handlers) or `apiNoPrecommit`.

## 1. Links in an open shadow tree

- [x] 1.1 A link in an open shadow tree is followed in place, both drivers (`column: a link in an open shadow tree is followed in place`)
- [x] 1.2 `data-templstack-replace` on the link, or on a light-DOM ancestor of the host, replaces the entry (`column: data-templstack-replace on the link replaces`, `column: data-templstack-replace on a light-DOM ancestor of the host replaces`)
- [x] 1.3 `data-templstack-reload` on a light-DOM ancestor of the host loads a document; a modified click is the browser's (`column: data-templstack-reload on a light-DOM ancestor of the host loads a document`, `column: a modified click is the browser's`)
- [x] 1.4 A link two shadow trees deep reads `data-templstack-replace` around the outer host (`column: a link two shadow trees deep, data-templstack-replace around the outer host: replaced`)
- [x] 1.5 An inner shadow link inside an outer light-DOM link wins, with its own ancestors' attributes (`column: inside a light-DOM link around the host, the inner link wins`, `column: open root inside a light-DOM link with data-templstack-replace: the inner link replaces`)

## 2. Finding the link in the composed path

- [x] 2.1 A shadow link around slotted content is found when the slotted child is clicked (`column: slotted content of a shadow link: the shadow link is followed in place`)
- [x] 2.2 A light-DOM link slotted into a host is found; its light-DOM ancestors count, the shadow wrappers around the slot do not (`column: a light-DOM link slotted into a host is followed in place, its own ancestors' attributes counted`)
- [x] 2.3 A link its own click handler detached is followed in place, nothing thrown (`column: a link its handler detached is followed in place, nothing thrown`)
- [x] 2.4 An event without a composed path, on the host, is the browser's (`history: a click without composedPath on the host is the browser's`)
- [x] 2.5 `targetOf` and `closestAcross` (`targetOf: the composed path's first node, else the target`, `closestAcross: past a shadow root to its host's ancestors`)

## 3. Closed shadow trees

- [x] 3.1 A link in a closed shadow tree is the browser's under the History driver, and under the Navigation API when its navigate event's source is the host; in place when the source is the inner link (`column: a link in a closed shadow tree` rows, with `sourceElement the host` / `the inner link`)
- [x] 3.2 Closed root inside a light-DOM link, Navigation API: an intercepted navigation goes to the destination the browser names, not the outer href (`column: closed root inside a light-DOM link, sourceElement the host: the destination the browser names, not the outer href`, `... the inner link: ...`)

## 4. Navigation API driver

- [x] 4.1 A source retargeted to the host: the click's own link decides, also inside a light-DOM link (`column: a shadow link, sourceElement the host: the inner link is followed in place`, `column: a shadow link inside a light-DOM link around the host, sourceElement the host: the inner link is followed in place`)
- [x] 4.2 A shadow link to the address of the entry a pending back reached adds an entry after it (`column: a shadow link to the address of the entry a pending back reached adds an entry after it`)
- [x] 4.3 A `replaceState` in a window click listener leaves the click's link to its navigation, with or without `sourceElement` (`column: a replaceState in a window click listener leaves the click's link to its navigation, sourceElement the host`, `..., no sourceElement`)

## 5. Prefetch

- [x] 5.1 A hover over slotted content of a shadow link fetches the shadow link ahead (`a hover over slotted content of a shadow link fetches the shadow link ahead`)
- [x] 5.2 A hover over a shadow link fetches it ahead, preload on a light-DOM ancestor (`a hover over a shadow link fetches it ahead, preload on a light-DOM ancestor`)

## 6. The known limit (recorded, not a scenario)

- [x] 6.1 Closed root inside a light-DOM link, History driver: the outer href is followed in place, also with `data-templstack-replace` (`history: known limit: closed root inside a light-DOM link: the outer href is followed in place`, `history: known limit: closed root inside a light-DOM link with data-templstack-replace: the outer href is followed in place`)
- [x] 6.2 Navigation API: the outer href replaces with `data-templstack-replace`, and is pushed when it leads to the address a pending back reached (`column: known limit: closed root inside a light-DOM link with data-templstack-replace: the outer href replaces`, `column: known limit: closed root inside a light-DOM link to the address a pending back reached: the outer href is pushed`)
