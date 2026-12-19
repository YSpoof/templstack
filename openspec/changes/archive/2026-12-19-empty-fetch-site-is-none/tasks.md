# Tasks

- [x] 1.1 An empty `Sec-Fetch-Site` gets, at a page, a path that names nothing, a protected and an open endpoint, a form post, an upload hook and a procedure, with an `Origin` equal to the Host or none, exactly the answer of a client that sends neither header; with a foreign `Origin` the one 403, but at the open endpoint (`ui/uitest` `TestEmptyFetchSiteIsNone`, `TestNonBrowserClientsPassTheCrossOriginCheck`, `TestCrossSiteRefusalIsOneAnswer`)
- [x] 1.2 The framework's endpoints and the development stream take an empty value for none (`ui` `TestCallRejected`, `TestShardRejected`, `TestDevEventsSecFetchSiteValues`, `TestDevEventsRefuseCrossSite`)
- [x] 1.3 `docs/securityanswers.md`, `docs/dev.md`
