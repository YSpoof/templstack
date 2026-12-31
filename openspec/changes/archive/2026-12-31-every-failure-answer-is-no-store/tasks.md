## 1. The rule (`ui/fail.go`, `ui/cookie.go`)

- [x] 1.1 A failure page or plain answer is `no-store` behind a public chain,
      with a cookie or none (`TestFailureNeverStored`,
      `TestEndpointFailureNeverStored`, `TestPageCacheControl`)
- [x] 1.2 Endpoints, forms, upload hooks, refused `GET`s and lost contexts
      answer through it (`TestRefusedCallNeverStored`,
      `TestRefusedFormNeverStored`, `TestRefusedGetNeverStored`)
- [x] 1.3 Refusals before any chain and the generated handler's own
      (`TestRefusalBeforeTheChainNeverStored`,
      `TestErrorAnswersAreNeverStored`, `TestMethodNotAllowedIsNotStored`,
      `TestListedMethodsShowThePattern`)
- [x] 1.4 One `no-store` line, no CDN field (`TestFailureForEveryCache`)
- [x] 1.5 It holds as the header leaves; the status written decides
      (`TestFailureNeverStoredAsTheHeaderLeaves`)
- [x] 1.6 Successes, redirects and a middleware's own refusal keep theirs
      (`TestOwnAnswerKeepsItsCache`, `TestRouteAnswerCache`)
- [x] 1.7 A request the framework does not serve, and a path rule's headers
      (`TestUnservedErrorPageNeverStored`,
      `TestFailureBehindAPathRuleNeverStored`)
- [x] 1.8 A file's refused precondition or range, and what is sent keeps its
      headers (`TestFileFailureNeverStored`,
      `TestGuardedFileFailureNeverStored`, `TestStreamedFileKeepsReadFrom`,
      `TestEmbeddedAssetsAnswerAsHeldBytes`)

## 2. What the specs said before

- [x] 2.1 Error pages and view navigations (`TestErrorPage503Headers`,
      `TestGetWithViewNavigationHeadersFollowsAccept`,
      `TestViewNavigationToFailAnswersAsNavigation`,
      `TestAnswerFailureNotFound`)
- [x] 2.2 Sessions and flashes (`TestSessionPagesAreNotStored`,
      `TestFormFailureOfASession`, `TestFlashOfARender`)
- [x] 2.3 The runtime's requests of a missing page
      (`browser/e2e` `TestMissingPageInPlaceByAccept`)
