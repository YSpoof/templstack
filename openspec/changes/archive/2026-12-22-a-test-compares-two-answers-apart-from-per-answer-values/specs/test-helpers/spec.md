## ADDED Requirements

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
