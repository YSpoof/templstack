# Tasks

- [x] 1.1 The document that finds the mark keeps its visitor's tag, and asks again once for the first equal one (`browser/test/sessionNews.mark.test.mjs`: `the document that found the mark asks its live parts again for the first page of its own tag, once`, `two documents of one sign-in start at once: each asks its live parts again once`)
- [x] 1.2 A page of no visitor knows no tag (`browser/test/sessionNews.mark.test.mjs`: `a document that found the mark and names no visitor knows no tag: the next such document is news to it`)
- [x] 1.3 An old document takes the next tag as news (`browser/test/sessionNews.mark.test.mjs`: `a document of the old session that finds the mark takes the next document's tag as news, once`)
- [x] 1.4 The other tabs hear of the mark whatever the tag (`browser/test/sessionNews.mark.test.mjs`: `the same account signs in again, its tag the same: the mark's news reaches the other tabs`)
- [x] 2.1 The page leads to the login after a restart (`browser/test/sessionGone.news.test.mjs`: `the page that found the mark refreshes once after a restart, whatever pages of its visitor started since`, `the page that found the mark hears its own tag while hidden: it refreshes for a session lost meanwhile`; `examples/own_session` `TestForgottenSessionAfterAnotherWindow`)
- [x] 3.1 `docs/ownsessions.md`, When refresh does nothing
