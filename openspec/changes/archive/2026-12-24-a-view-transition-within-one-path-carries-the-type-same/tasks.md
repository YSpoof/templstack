## 1. The runtime

- [x] 1.1 `same` beside `forward` for a link to the path on screen, not for another path; query and fragment ignored (`browser/test/navigate.transitionSame.test.mjs`: `a link to the path on screen is typed same beside forward; another path is not`, both drivers)
- [x] 1.2 A GET form to the path on screen is typed `same` (`a GET form to the path on screen is typed same`)
- [x] 1.3 Back and forward within one path are typed `same`, across paths not (`back and forward within one path are typed same, across paths not`)
- [x] 1.4 `ui.Go` and a redirect compare the path finally shown (`ui.Go and a redirect compare the path finally shown with the one left`)
- [x] 1.5 A final slash and another escaping make no other path (`a final slash and another escaping make no other path`)
- [x] 1.6 A move to a fragment runs no transition (`a move to a fragment runs no transition`)
- [x] 1.7 The types are the shared table's; without types the transition is untyped (`browser/test/transition.test.mjs`: `the transition types are the shared table's`, `aroundSwap adds the type same to a navigation's; untyped without types`)
- [x] 1.8 A shard's transition carries `shard` alone (`browser/test/runtime.transition.test.mjs`: `a shard that opted in updates inside a transition of type shard`)
- [x] 1.9 Chrome, both drivers: the page's CSS selects `same` for another query of the path, not for another path (`browser/e2e` `TestNavigationTransitionInRealTime`)
- [x] 1.10 The same under both policies without a nonce, from a stylesheet (`browser/e2e` `TestRunsUnderPolicyWithoutNonce/navigation` and its Trusted Types run)
- [x] 1.11 A navigation superseding a held one compares with the path on screen (`browser/test/navigate.transitionSame.test.mjs`: `a navigation superseding a held one compares with the path on screen`)
- [x] 1.12 A traversal of two entries compares its ends (`a traversal of two entries compares its ends, not the entries between`)
- [x] 1.13 Which paths are one (`an escaped slash is no separator`, `a malformed escape compares as written`, `the root is its own path, and letters keep their case`)
- [x] 1.14 The fragment of the document loaded does not count (`a fragment of the document loaded does not count`)

## 2. Docs and example

- [x] 2.1 `docs/transitions.md` ("Navigations", with the redirect of a write's render or a refresh) and `docs/reference.md`: no test, read against the code
- [x] 2.2 `examples/transitions` styles `same`: both pages carry the selector (`examples/transitions` `TestPagesOptIn`)
