## 1. Follow

- [x] 1.1 A chain of document redirects is walked one call a hop, each hop the request `Get` sends; a 307 and a 308 of a `GET` are followed as a `GET` (`ui/uitest` `TestFollowDocument`)
- [x] 1.2 A guard's redirect lands on its page, in a document and in place (`TestFollowGuard`)
- [x] 1.3 A form's redirect, document or in place, lands on its page with the flash cookie, the request being `Get`'s or `Navigate`'s; the documented example (`TestFollowSubmission`, `TestSignUpLands`)
- [x] 1.4 A procedure's redirect is a navigation in place (`TestFollowProcedure`)
- [x] 1.5 The hop carries the client's `Header` and cookies as the helper does, for `New`, `NewPlain` and `From` clients (`TestFollowSendsWhatTheHelperSends`)
- [x] 1.6 The cookies the redirecting answer set are sent with the hop (`TestFollowSendsTheCookiesOfTheRedirect`)
- [x] 1.7 The address is resolved against the request's URL, the fragment dropped, the rest as written (`TestFollowAddress`)
- [x] 1.8 `FollowFrom` sends the head digest of the page on screen, `Follow` none (`TestFollowFrom`)

## 2. Refusals

- [x] 2.1 No redirect, a 3xx a browser does not follow, no `Location`, a nil answer (`TestFollowRefusals`)
- [x] 2.2 A 307 or 308 of a request that was not a `GET` (`TestFollowRefusals`)
- [x] 2.3 Another origin, a destination the runtime refuses, an address that does not parse; no request sent (`TestFollowRefusals`)
- [x] 2.4 `FollowFrom` with a nil answer, a nil page and a document redirect (`TestFollowRefusals`)
- [x] 2.5 The exported names (`TestExportedNames`)

## 3. Docs

- [x] 3.1 `docs/testing.md` ("Following a redirect", the `Accept` table): no test, read against the code
