# Tasks

- [x] 1.1 The live connection's retries after the server's `reconnect` only mark until it opens (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a connect it does not open: the retry refreshes nothing, nor one after it`)
- [x] 1.2 An open that says nothing of the session, or a page shown, ends the hold (`browser/test/sessionGone.news.test.mjs`: `the retry that opens and says nothing is gone, or a page shown, ends the hold of the server's reconnect frame`, `a renewal that says nothing is gone leaves the live connection its refresh after a loss`)
- [x] 1.3 News outlasts that open (`browser/test/sessionGone.news.test.mjs`: `news before or during the hold of the server's reconnect frame outlasts the open that ends it`)
- [x] 1.4 An open that keeps no shard ends the hold as well (`browser/test/sessionGone.news.test.mjs`: `a page with a server event alone: the retry that opens ends the hold too, though it keeps no shard`)
- [x] 1.5 A refused open, or the page hidden and shown, does not end it, and a page shown does not free the connect under way (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a refused open, or the page hidden and shown: neither ends the hold`, `a page shown while the connect after the server's reconnect frame is under way: that answer only marks`)
- [x] 2.1 `docs/ownsessions.md`, When refresh does nothing
