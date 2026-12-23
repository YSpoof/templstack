## MODIFIED Requirements

### Requirement: Following a redirect
`c.Follow(a)` SHALL send the one request a browser, or the runtime, sends next
for the redirecting answer `a`, with the client's `Header` and cookies, those
`a` set included, and return its answer, which may redirect again: a chain is
followed one call a hop, and there SHALL be no limit of hops. A document
redirect, a 301, 302 or 303 with `Location`, and a 307 or 308 of a request
that was a `GET`, SHALL be loaded as a document with `GET`, as `Get` sends it.
The runtime's redirect answer, a 204 whose destination `Answer.Redirect`
reads (from `Navigate`, `Submit` with `InPlace`, `Call`, `ViewNavigate` and
the like), SHALL be a navigation in place to that destination, as `Navigate`
sends it. A `Location` SHALL be resolved against the URL of the request that
was answered, as a browser does; its fragment SHALL be dropped and the path
and query sent as written, an escaped slash and a `&` of the query as they
are. A destination of the same origin written absolutely, a default port
included, is its path and query. `c.FollowFrom(from, a)` SHALL send the
runtime's redirect as `NavigateFrom(from, ...)` sends it, with the head digest
of the page `from` on screen; `Follow` names no page, so it SHALL send none.
`Follow` and `FollowFrom` SHALL fail the test, naming the helper and the
reason, before any request is sent, for a nil answer, an answer that is no
redirect (a status outside 3xx and a 204 without a destination), a 3xx a
browser does not follow (not 301, 302, 303, 307 or 308), a 3xx without
`Location`, a 307 or 308 of a request that was not a `GET` (the browser repeats
it with its body, which the client does not keep: it is sent with `Do`), an
address of another origin (another host, port or scheme, or an address that is
not an `http` or `https` one), an in-place destination the runtime refuses
(not a path that starts with one `/`, and not an absolute URL), and an address
that does not parse. `FollowFrom` SHALL fail the test also for a nil `from`
and for a document redirect, which loads a new document and leaves no page on
screen.
An item of a page data answer is the answer of no request of its own, so a 307
or 308 it holds SHALL fail `Follow` as one of a request that was not a `GET`
does, the message naming no method, and nothing SHALL be sent.

#### Scenario: A chain of document redirects
- **WHEN** `/one` answers 301 to `/two`, `/two` answers 302 to `/echo`, and a test calls `Follow` on the answer of `Get("/one")` and then on its answer
- **THEN** each call sends the request `Get` sends for that address and the last answer is the page of `/echo`, so `Follow` called twice walks the chain (`ui/uitest` `TestFollowDocument`)

#### Scenario: A 307 and a 308 of a GET
- **WHEN** a `GET` is answered 307 to `/echo?a=1` and another 308 to `/echo?a=2`
- **THEN** `Follow` sends a `GET` of each address (`TestFollowDocument`)

#### Scenario: A guard in a document and in place
- **WHEN** a client that is not signed in follows the answer of `Get("/members")`, and the answer of `Navigate("/members")`
- **THEN** each lands on the sign-in page with status 200 (`TestFollowGuard`)

#### Scenario: A form's success redirect
- **WHEN** a document submission answers 303 and a submission `InPlace` answers 204, both to `/welcome` with a flash cookie, and `Follow` is called on each
- **THEN** the hop carries the flash cookie the answer set, the page shows `Saved`, and the request is the one `Get("/welcome")` sends for the first and `Navigate("/welcome")` for the second (`TestFollowSubmission`, `TestSignUpLands`)

#### Scenario: A procedure's redirect
- **WHEN** `Follow` is called on the answer of a call that redirects to `/`
- **THEN** it sends the request `Navigate("/")` sends, and the answer is the page without a redirect (`TestFollowProcedure`)

#### Scenario: The cookies of the redirecting answer
- **WHEN** an answer of 303, and one of 204 with a destination, each set a cookie and are followed
- **THEN** the request of each hop carries that cookie (`TestFollowSendsTheCookiesOfTheRedirect`)

#### Scenario: The address of the hop
- **WHEN** `/dir/sub/page?page=1` answers 303 to `../x`, `other`, `?page=2`, `#top`, `/landing#top`, `https://localhost/echo?x=1&y=%26#f`, `https://localhost`, `https://localhost:443/echo`, `//localhost/echo/a`, `/echo/a b` and `/echo/a%2Fb?x=1&y=2`, and, as a 204, to `/echo/a%2Fb?x=1&y=2` and `https://localhost/echo?x=1&y=2`, and a client of `NewPlain` for `lan.example` follows a 303 to `http://lan.example/echo?x=1`
- **THEN** the request targets are `/dir/x`, `/dir/sub/other`, `/dir/sub/page?page=2`, `/dir/sub/page?page=1`, `/landing`, `/echo?x=1&y=%26`, `/`, `/echo`, `/echo/a`, `/echo/a%20b`, `/echo/a%2Fb?x=1&y=2`, then for the 204s `/echo/a%2Fb?x=1&y=2` and `/echo?x=1&y=2` with `X-Templstack-Navigate: 1`, and `/echo?x=1` for the plain client (`TestFollowAddress`)

#### Scenario: From the page on screen
- **WHEN** a test follows with `FollowFrom` the answer of `Navigate("/members")` and the answer of a `ViewNavigate` that redirects to `/signin`, from the page `/signin` got with `Get`, and follows the first with `Follow` too
- **THEN** each `FollowFrom` request is the one `NavigateFrom(from, "/signin")` sends, with the one `X-Templstack-Head` of that page, and the request of `Follow` carries none (`TestFollowFrom`)

#### Scenario: What is no redirect
- **WHEN** `Follow` is called with nil, with a 200, with a 204 without a destination, with a 304 and a 300 that have `Location`, and with a 301 without `Location`
- **THEN** the test fails naming `uitest.Follow` and, in turn, `nil`, `no redirect` and the status, `no redirect a browser follows`, and `no Location` (`TestFollowRefusals`)

#### Scenario: A 307 or 308 of a POST
- **WHEN** `Follow` is called on a 307 and on a 308 of a `POST`
- **THEN** the test fails naming `uitest.Follow`, the status, `POST` and `Do`, and no request is sent (`TestFollowRefusals`)

#### Scenario: Another origin and an address no browser sends
- **WHEN** `Follow` is called on a 303 to `https://evil.example/x`, to `https://localhost:8443/x`, to `http://localhost/x`, to `mailto:a@b.example`, on a 204 to `https://evil.example/x`, on a 204 to `../x` and to `//localhost/x`, and on a 303 to `/echo/%zz`
- **THEN** the test fails for each naming `uitest.Follow` and the address, with `another origin` for the first five, `runtime refuses` for the next two and `no address` for the last, and no request to a destination is sent (`TestFollowRefusals`)

#### Scenario: FollowFrom refuses
- **WHEN** `FollowFrom` is called with a nil answer, with a nil `from`, with a 303 answer of `Get`, and with a 204 to another host
- **THEN** the test fails naming `uitest.FollowFrom` and, in turn, `answer is nil`, `page on screen is nil`, `new document` with `Follow`, and `another origin` (`TestFollowRefusals`)

#### Scenario: The exported names
- **WHEN** the exported names of package `uitest` are listed
- **THEN** they hold `Client.Follow func(a *Answer) *Answer` and `Client.FollowFrom func(from, a *Answer) *Answer` (`TestExportedNames`)

#### Scenario: A derived answer
- **WHEN** the item of a page data answer, its status set to 307, is followed, without a `Location` and with `Location: /echo`
- **THEN** the test fails with `uitest.Follow: the 307 answer has no Location`, and with `uitest.Follow: the 307 answer is of no request of its own (an item, a render): follow the answer it comes from`, and no request is sent (`ui/uitest` `TestFollowDerivedAnswer`)

### Requirement: Comparing two answers
`Answer.Stable()` SHALL return the whole answer as one text, for `==` or a map
key: the status, one line `Name: value` per header value (the headers sorted
by name, each name's values in the order sent; `\`, CR and LF written `\\`,
`\r` and `\n` in names and values, a `:` in a name written `\x3a`), a blank
line, and the body. The text SHALL be one-to-one: every `⟦` of the answer is
written doubled, and a placeholder is `⟦KIND⟧`, numbered from 1 by first
appearance (`⟦TOKEN1⟧`, `⟦TOKEN2⟧`) when the answer holds several of a kind,
so two answers give the same text only when they are equal apart from
replaced values.

Replaced SHALL be only the values the framework makes anew for every answer,
read from where the framework wrote them and only when they have its exact
shape: the render's token (`⟦TOKEN⟧`, 26 characters of base32) wherever it
stands in the header values and the body, and the token of each shard render
a call's answer carries; the token of the session cookie (`⟦SESSION⟧`, 43
characters of base64url, the cookie's name with or without `__Host-`); the
expiry and tag of the flash cookie (`⟦FLASHSEAL⟧`, digits, `|` and a tag of 43
characters of base64url), its kind and text staying; the sealed `token` and
`stored` members (`⟦UPLOAD⟧`) and the `expires` number (`⟦EXPIRES⟧`) of a
direct upload's hook answer (a 200 to a request whose query names `_upload`;
`expires` only beside such a sealed member and of at most 12 digits, so an
application's own JSON keeps its `expires`); and the nonce of the runtime's script element
(`⟦NONCE⟧`), also in header values, when it has 16 or more characters of
base64, base64url or hexadecimal. Anything else SHALL stay as sent, so a
difference there shows: also a value at one of those places that has not the
shape (an application's own `session` or `flash` cookie, a short nonce, a
token header an application set), and a token-shaped string in visitor data
that is not this answer's.

A body sent with `Content-Encoding: gzip` SHALL be compared decoded, the
header kept and a `Content-Length` written as the decoded length; a gzip body
that does not decode SHALL fail the test. Another encoding SHALL stay bytes.
An answer derived from another by `Item` or `Carried` SHALL have that
answer's headers without `Content-Length`, and its item's JSON as body;
`Rendered` SHALL have the headers of its shard's own answer.
A nonce SHALL be read from the runtime's script element and from every closed
`'nonce-VALUE'` source, the keyword in any case, of the answer's
`Content-Security-Policy` and `Content-Security-Policy-Report-Only` headers,
whether the answer holds a page or not, and each SHALL be replaced wherever its
exact value stands in a header value or the body. The policies SHALL be read as
a browser reads them: a comma ends a policy, a semicolon a directive, ASCII
whitespace separates a directive's name and its sources, and a directive's name
is no source. A nonce under 16 characters or outside the alphabet, an unclosed
source and a nonce-shaped word that is no such source SHALL stay as sent, and
the other sources of the policy SHALL still count.
The value of a replaced nonce SHALL NOT show: a nonce of 16 or more characters
that is constant per route reads as a random one does. A shard's render
(`Rendered`) carries no policy header, so a nonce written inside it stays as
sent.

An answer built from `Status`, `Header` and `Body` alone is a whole answer:
`Stable` SHALL give the text of a client's answer of the same three: it is read
as a client's, a gzip body decoded and its `Content-Length` the decoded
length. It names no request, so a direct
upload hook's token and `expires` SHALL stay as sent. It has no test to fail,
so its gzip body that does not decode SHALL panic with the same message. The
other methods of `Answer` need an answer that came from a `Client`.

#### Scenario: Two answers of one handler
- **WHEN** a client asks twice the same page, error page, plain error, navigation, resource, stream, shard refresh, 204 redirect, view navigation, page data request, call that starts a session, form that sets a flash, and a page and an error page of a handler that gives each request a nonce
- **THEN** the two texts of each pair are equal, the recorder adds no `Date`, and a render's token is no longer in the text (`ui/uitest` `TestStableAlike`)

#### Scenario: The placeholders
- **WHEN** a call signs a visitor in, a form sets a flash, and a handler with a nonce renders the page
- **THEN** the texts hold the line `Set-Cookie: __Host-session=⟦SESSION⟧; Path=/`, the line `Set-Cookie: __Host-flash=success%3ASaved|⟦FLASHSEAL⟧; Path=/`, the line `Content-Security-Policy: script-src 'nonce-⟦NONCE⟧'` and the script element ` nonce="⟦NONCE⟧" data-templstack-token="⟦TOKEN⟧"` (`ui/uitest` `TestStableAlike`)

#### Scenario: A refused name and an unknown one
- **WHEN** a page its guard refuses and a path under it that names no page are asked, with the client's `Get` and with a plain request without `Accept`
- **THEN** each pair is 404 with the same text (`ui/uitest` `TestStableRefusedAsUnknown`, `TestRefusedAnswersAsUnknown`)

#### Scenario: A difference that shows
- **WHEN** two answers differ in a byte of a marker comment, a byte of a `data-ts-` value beside the token, a marker of another token, a byte of a header, a header more, the order of a header's values, the status, the length of the body, or an application's cookie
- **THEN** the texts differ (`ui/uitest` `TestStableSeesDifferences`)

#### Scenario: The flash cookie
- **WHEN** two answers differ in the expiry of the flash cookie, and two others in its text
- **THEN** the first two give the same text and the others differ (`ui/uitest` `TestStableFlash`)

#### Scenario: A token-shaped string in visitor data
- **WHEN** a call's answer holds a token-shaped argument of the visitor, and a page holds one in a marker comment and in text beside its own token
- **THEN** the visitor's string stays in the call's text, which holds no `TOKEN`, and twice in the page's text, where the page's own token reads `⟦TOKEN⟧` (`ui/uitest` `TestStableVisitorToken`)

#### Scenario: Several renders in one answer
- **WHEN** a call's answer carries one shard render, and another answer carries two renders of tokens `A` and `B`, in that order
- **THEN** the first reads `"token":"⟦TOKEN⟧"` and the second `⟦TOKEN1⟧` for `A` and `⟦TOKEN2⟧` for `B` (`ui/uitest` `TestStableSeveralTokens`)

#### Scenario: A value without the framework's shape
- **WHEN** two answers differ in a `session=1` cookie, a `flash=a|11|22` cookie, an `X-Templstack-Token: 7` header with no render token, or a nonce of two characters
- **THEN** the texts differ; a token-shaped value in the `X-Templstack-Token` header and the body, and a nonce of 17 characters, read as placeholders and give the same text (`ui/uitest` `TestStableApplicationValues`)

#### Scenario: One-to-one
- **WHEN** two answers differ in a line break in a header value against a header more, a colon in a header name against a colon in a value, a backslash against a line break, a replaced token against the word `TOKEN` in the body, or a replaced token against `⟦TOKEN⟧` written in the body
- **THEN** the texts differ (`ui/uitest` `TestStableOneToOne`)

#### Scenario: A direct upload's hook answers
- **WHEN** a direct upload's `begin` and `complete` hook answers are asked twice, a second apart
- **THEN** the bodies differ and the texts are equal, with `"token":"⟦UPLOAD⟧"`, `"stored":"⟦UPLOAD⟧"` and `"expires":⟦EXPIRES⟧`; a member renamed from `expires` to `expired` shows (`ui/uitest` `TestStableUploadHooks`)

#### Scenario: An application's JSON keeps its expires
- **WHEN** two answers of an application's own JSON differ in their `expires` member, at an address whose query names `_upload`, at a path that merely contains `&_upload=1`, and at a plain path; and a hook's answer has an `expires` of 13 digits
- **THEN** the texts differ in each case, while a hook's answer with a sealed `stored` member has its `expires` replaced (`ui/uitest` `TestStableUploadHooksOnly`)

#### Scenario: A gzip body
- **WHEN** a handler compresses its answers and sets `Content-Encoding: gzip` and the compressed `Content-Length`
- **THEN** two answers give the same text, which is the uncompressed answer's text with the two header lines added, `Content-Length` the decoded length; another page differs; a body that is not gzip fails the test naming `uitest.Stable` and `does not decode`; a body sent with `Content-Encoding: br` stays bytes (`ui/uitest` `TestStableGzip`)

#### Scenario: Derived answers
- **WHEN** `Item` and `Carried` of two like answers, and `Rendered` of a call's answer, are read
- **THEN** the two items give the same text, as the two carried items do; the text of an item starts with `200` and the headers of its answer and does not end in a blank line; the render's text holds `X-Templstack-Token: ⟦TOKEN⟧` and its content (`ui/uitest` `TestStableDerived`)

#### Scenario: An item leaves out the length
- **WHEN** a handler sets `Content-Length`, and a page data request of one read and one of two reads are asked
- **THEN** the first item's text has no `Content-Length` and equals the second request's first item (`ui/uitest` `TestStableDerivedLength`)

#### Scenario: The method is in the API
- **WHEN** the exported API of `ui/uitest` is listed
- **THEN** it holds `Answer.Stable func() string` (`ui/uitest` `TestExportedNames`)

#### Scenario: The policy's nonce without a page
- **WHEN** an application that names a fresh nonce in the `Content-Security-Policy` of every answer is asked twice for a plain 404, its `HEAD`, a form's redirect and a resource's JSON
- **THEN** no body holds a script, the two texts of each pair are equal, and each holds the line `Content-Security-Policy: script-src 'nonce-⟦NONCE⟧'` (`ui/uitest` `TestStableNonceWithoutPage`)

#### Scenario: One nonce in the policy and the script element
- **WHEN** a page whose script element carries the nonce its policy header names is read
- **THEN** both read `⟦NONCE⟧`, unnumbered (`ui/uitest` `TestStableNonceOfPage`)

#### Scenario: The sources a browser reads
- **WHEN** an answer's policy names a nonce in `Content-Security-Policy-Report-Only`, two nonces in two directives, one nonce twice, `'NONCE-…'` in upper case, between tabs, in the second policy of a comma list, or beside `'nonce-abc'`, and one nonce is in two `Content-Security-Policy` lines and the report-only header
- **THEN** each such source reads `⟦NONCE⟧`, two nonces `⟦NONCE1⟧` and `⟦NONCE2⟧`, `'nonce-abc'` stays, the value is replaced in the body too, and two answers that differ only in that last nonce give the same text (`ui/uitest` `TestStableNoncePolicies`)

#### Scenario: What is no nonce source
- **WHEN** two answers differ in a nonce of 3 or 15 characters or with a `.`, in one of another header, in an unclosed source (also one a `;` ends), in a word without the opening quote or inside another source, in a hash, in a directive's name, in one after a non-ASCII space, in another directive beside the nonce, in the policy's nonce against the body's, or in which of two nonces the body holds
- **THEN** the texts differ, and a nonce source in another header stays as sent beside a policy whose nonce is replaced (`ui/uitest` `TestStableNonceSeen`)

#### Scenario: A constant nonce
- **WHEN** two answers differ only in a nonce each keeps constant, of 16 or more characters, and two others only in a short one
- **THEN** the first two give the same text and the others differ (`ui/uitest` `TestStableConstantNonceReadsAsARandomOne`)

#### Scenario: A refused name and an unknown one under a nonce policy
- **WHEN** an application names a fresh nonce in the policy of every answer, and a page its guard refuses and a path that names no page are asked, for the error page and for the plain answer
- **THEN** each pair gives the same text, the policy reading `'nonce-⟦NONCE⟧'` (`ui/uitest` `TestStableRefusedAsUnknownUnderANoncePolicy`)

#### Scenario: An answer built by hand
- **WHEN** an answer is built from the `Status`, `Header` and `Body` of a client's page and error page (with a nonce, with a `Content-Length`, and gzipped), from an `httptest.ResponseRecorder`, from a status 204 alone, from a status and a body with `⟦`, and two differ only in `Content-Length`
- **THEN** each of the client's gives the client's text, with its `Content-Length`; the recorder's starts with `404` and ends with its body; the last three read `204` with a blank line, the body with `⟦⟦`, and two different texts (`ui/uitest` `TestStableByHand`, `TestStableByHandNoHeader`)

#### Scenario: A gzip body that does not decode, without a test
- **WHEN** `Stable` is called on a hand-built answer of `Content-Encoding: gzip` whose body is not gzip, or is cut short
- **THEN** it panics with a message that starts `uitest.Stable: the body is sent with Content-Encoding gzip and does not decode: ` (`ui/uitest` `TestStableByHandBadGzip`)

#### Scenario: A hand-built upload hook answer
- **WHEN** a hand-built answer of status 200 holds a sealed `stored` member and `expires`
- **THEN** its text holds both as sent (`ui/uitest` `TestStableByHandUploadHook`)
