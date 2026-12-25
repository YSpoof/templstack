## 1. The runtime

- [x] 1.1 A link no longer in the document leaves the decision to the `html` element; its own `off`, and that of `html`, win; its own mark turns it on; a shard's decision is unchanged (`browser/test/transition.test.mjs` "a link no longer in the document leaves the decision to the html element")

- [x] 1.2 The marks above a shadow host count for a link in its tree (`browser/test/transition.test.mjs` "the marks above a shadow host count for a link in its tree")

- [x] 1.3 The value `paths` starts no transition for a navigation that would carry `same`, on the element or an ancestor; another path animates; a shard's mark takes it as any value (`browser/test/transition.test.mjs`, `browser/test/navigate.transitionSame.test.mjs`)

## 2. Docs

- [x] 2.1 `docs/transitions.md` "Who decides" says when the marks are read
- [x] 2.2 `docs/transitions.md` describes `paths` and the moment without a pointer while the browser captures
