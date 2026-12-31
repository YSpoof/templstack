# flash-messages Specification

## Purpose

Flash messages carry one short message, such as "Saved" after a form
succeeds, to the visitor with whatever answer the request gets: to the page
shown next after a redirect, to the page the same request renders, or, for a
request of the runtime that does not navigate, as an event the page's
scripts show. `ui.Flash` is the one call for "tell the visitor", with or
without JavaScript.

## Requirements

### Requirement: Setting a flash
`ui.Flash(ctx, kind, text)` SHALL set the flash of the request ctx belongs
to. The last call in a request SHALL win. ctx is as for `ui.SetCookie`; with
another it SHALL panic. In a stream, and in a shard rendered on the runtime's
request, it SHALL panic with a message that names `ui.Flash` and the kind of
request.

#### Scenario: Two calls
- **WHEN** a function calls `ui.Flash(cx, "info", "a")` and then `ui.Flash(cx, "success", "b")`
- **THEN** the visitor is shown kind `success` and text `b` only

#### Scenario: Flash in a stream
- **WHEN** a stream's function calls `ui.Flash(cx, "info", "x")`
- **THEN** the function panics with a message that names `ui.Flash` and the stream

#### Scenario: Flash in a shard rendered again
- **WHEN** a shard's component calls `ui.Flash(ctx, "info", "x")` during a shard request of the runtime
- **THEN** the answer is a logged 500 whose log names `ui.Flash`

### Requirement: Kind and text of a flash
A kind SHALL be 1 to 32 bytes of `a` to `z`, `0` to `9` and `-`. A text SHALL
be valid UTF-8 of 1 to 1024 bytes. `ui.Flash` with another kind or text SHALL
panic with a message that names `ui.Flash` and does not hold the text.

#### Scenario: Text too long
- **WHEN** a form's function calls `ui.Flash(cx, "info", t)` with `t` of 1025 bytes
- **THEN** the answer is a logged 500 and the log does not hold `t`

#### Scenario: Kind with a space
- **WHEN** `ui.Flash(ctx, "big news", "x")` is called
- **THEN** it panics naming `ui.Flash`

### Requirement: A flash with a redirect
A redirect answer (a 3xx but 304, or a 204 with `X-Templstack-Redirect`)
SHALL carry the flash set in its request in the reserved cookie `flash`,
with the framework's cookie flags and a life of 60 seconds; the next render
reads it with `ui.Flashed`. A redirect answer SHALL NOT delete a flash the
request carried and did not replace. An answer with a 5xx status, or of a
render that failed, SHALL deliver no flash.

#### Scenario: Flash before a redirect
- **WHEN** a form's function calls `ui.Flash(cx, "success", "Saved")` and `cx.Redirect("/items")` for a document submission
- **THEN** the 303 carries the cookie `flash`, and the render of `/items` reads kind `success` and text `Saved`

#### Scenario: Redirect in place
- **WHEN** a form's function calls `ui.Flash` and `cx.Redirect("/items")` for a runtime submission
- **THEN** the 204 carries the cookie and `/items`, fetched in place, reads the flash

#### Scenario: Stay without JavaScript
- **WHEN** a form's function calls `ui.Flash` and `cx.Stay()` for a document submission
- **THEN** the 303 to the page itself carries the cookie and that page reads the flash

#### Scenario: Redirect before the flash is shown
- **WHEN** a request carries a flash and its page renders `ui.Redirect("/signin")`
- **THEN** the 303 does not delete the cookie and `/signin` can read the flash

#### Scenario: Flash shown and a new one set in one request
- **WHEN** a request carries flash `a`, and its page calls `ui.Flashed(ctx)` and `ui.Flash(ctx, "info", "b")`, in either order, then renders `ui.Redirect("/next")`
- **THEN** the 303 carries flash `b` and `/next` reads `b`, never `a`

### Requirement: A flash in place
The answer of a procedure call or of a form submission of the runtime, with
a 2xx status or 422, that does not redirect SHALL carry the flash set in its
request in the header `X-Templstack-Flash` and set no cookie `flash`.

#### Scenario: Stay in place
- **WHEN** a form's function calls `ui.Flash(cx, "success", "Added")` and `cx.Stay()` for a runtime submission
- **THEN** the 204 with `X-Templstack-Stay` carries `X-Templstack-Flash` and no cookie `flash`

#### Scenario: Failure in place
- **WHEN** a form's function calls `ui.Flash` and returns `ui.Invalid("Name", "is taken")` for a runtime submission
- **THEN** the 422 carries `X-Templstack-Flash` and no cookie `flash`

#### Scenario: Procedure result
- **WHEN** a procedure calls `ui.Flash(cx, "info", "x")` and returns a result
- **THEN** the 200 carries `X-Templstack-Flash` and no cookie `flash`

### Requirement: A flash of a render
Any other answer SHALL deliver the flash set in its request through its own
render when `ui.Flashed` returned it there, and SHALL then carry nothing
more; else it SHALL carry it in the cookie `flash`, for the next render.

#### Scenario: Failure without JavaScript
- **WHEN** a form's function calls `ui.Flash(cx, "error", "Not saved")` and returns `ui.Invalid("Name", "is taken")` for a document submission, and the page calls `ui.Flashed`
- **THEN** the 422 page shows kind `error` and text `Not saved` and carries no cookie `flash`

#### Scenario: Flash set after the render read it
- **WHEN** a page's layout calls `ui.Flashed(ctx)`, which returns none, and the page then calls `ui.Flash(ctx, "info", "b")` and renders
- **THEN** the 200 carries the cookie `flash` and the next render reads `b`

### Requirement: The flash header
The value of `X-Templstack-Flash` SHALL be the percent-encoding of
`kind:text` that the cookie `flash` carries, as pinned in
`browser/testdata/flash.json`. The runtime SHALL check the kind and text by
the rules of `ui.Flash` and ignore a value that does not decode or breaks
them, reported in the console, dispatching nothing.

#### Scenario: Text outside ASCII
- **WHEN** a function calls `ui.Flash(cx, "info", "olá ✓ a+b:c")` and the answer carries the header
- **THEN** the event's text is `olá ✓ a+b:c`

#### Scenario: Header that breaks the rules
- **WHEN** an answer carries `X-Templstack-Flash: Big%3Ax`
- **THEN** no `templstack:flash` is dispatched and the console reports the refused flash

### Requirement: The flash event
On an answer to a procedure call or a form submission that carries
`X-Templstack-Flash`, the runtime SHALL dispatch `templstack:flash` on the
document once, not bubbling, not cancelable, `detail` `{ kind, text }`: for
a procedure's result after `Failed()` is cleared and `Pending()` and the
policy turn ended; for a form's 422 after its errors are set and `Pending()`
ended; for a stay after the shards are asked for and `Pending()` ended. It
SHALL come before the answer's application events.

#### Scenario: Toast after a stay
- **WHEN** a stay answer carries `X-Templstack-Flash: success%3AAdded`
- **THEN** `templstack:flash` is dispatched on the document with detail `{ kind: "success", text: "Added" }` before the answer's application events

#### Scenario: Procedure no longer pending
- **WHEN** the answer of a `save` call carries a flash and a listener of `templstack:flash` reads whether `save` is pending
- **THEN** it reads not pending, and the code that awaits the call has not resumed yet

### Requirement: Reading the flash
`ui.Flashed(ctx)` SHALL return the kind and text of the flash set earlier in
the request, else of the flash the request carried in its cookie, else two
empty strings. The first call in a request SHALL decide: every later call
SHALL return the same, and a flash set after it is not shown by that render.
A prefetch that carries the cookie SHALL NOT render, so only a page the
visitor opens reads the flash ("A page with a flash waiting is not fetched
ahead").

#### Scenario: Layout and page
- **WHEN** a layout and its page both call `ui.Flashed(ctx)` in one render
- **THEN** both get the same kind and text

#### Scenario: Next page
- **WHEN** the page that showed a flash is followed by another request
- **THEN** `ui.Flashed(ctx)` returns two empty strings there

### Requirement: Deleting the flash read
When the request carried a cookie `flash` and `ui.Flashed` was called, the
answer SHALL delete the cookie, unless the answer is a redirect, has a 5xx
status, or the render failed. A cookie longer than the framework's bound
of a cookie, whose tag is missing or is not the one this process writes for
the cookie's name, whose expiry is not 1 to 12 digits or has passed, that
does not decode, or whose kind or text breaks the rules of `ui.Flash`,
SHALL read as no flash and be deleted.

#### Scenario: Failed render
- **WHEN** a page reads the flash and a later component fails
- **THEN** the 500 carries no `Set-Cookie` and the next render reads the flash

#### Scenario: Forged cookie
- **WHEN** the request's cookie `flash` holds `%zz`
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Kind that breaks the rule
- **WHEN** the request's cookie `flash` decodes to kind `a b"><x` and text `hi`
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Cookie the program did not write
- **WHEN** the request's cookie `flash` holds `success%3Ahello` without a tag, as another service on the same host name can plant it
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

#### Scenario: Value that only looks sealed
- **WHEN** the request's cookie `flash` holds `success%3Ahello` with a tag made under another key, made for `__Host-flash`, truncated or altered, with the flash or the expiry altered under the kept tag, with trailing characters after the tag, with a third separator, without the expiry, or with an expiry that is not 1 to 12 digits under its own tag
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

### Requirement: A page with a flash waiting is not fetched ahead
A page request that carries `X-Templstack-Navigate: 1` and
`X-Templstack-Prefetch: 1` and a flash's cookie (`flash`, `__Host-flash`
in the secure form) that holds a flash this process sealed, not expired,
SHALL be answered `204 No Content` with
`Cache-Control: no-store` only and no body, without running the page, and
SHALL neither set nor delete the flash's cookie, also when a middleware read
the flash. The same SHALL hold for the page data request of a page the browser
renders from its view, a `POST` that carries `X-Templstack-Prefetch: 1`: it is
answered `204` with `Cache-Control: no-store` only, without a body, without
`X-Templstack-Page`, before any read runs and without running the page, and
leaves the cookie. The runtime SHALL drop that answer, report nothing, and
fetch the page on the click, by the request the click sends.

#### Scenario: Prefetch with a flash waiting
- **WHEN** a hover prefetch of `/items` carries the cookie `flash` with kind `success` and text `Saved`
- **THEN** the answer is a 204 with `Cache-Control: no-store`, the page function does not run, and the flash's cookie is neither set nor deleted

#### Scenario: The click shows the flash
- **WHEN** the visitor then clicks the link to `/items`
- **THEN** the runtime fetches `/items` without `X-Templstack-Prefetch`, the page shows the flash, and the answer deletes the cookie

#### Scenario: Prefetch with a cookie that holds no flash
- **WHEN** a prefetch of `/items` carries the cookie `flash` with the value `%zz`
- **THEN** it is answered with the page, which reads no flash and deletes the cookie

#### Scenario: Prefetch without a flash
- **WHEN** a prefetch of `/items` carries no cookie `flash`
- **THEN** it is answered with the page, as the click's fetch would be, and the click uses it

#### Scenario: Prefetch over plain HTTP declared
- **WHEN** outside development mode a prefetch of `/items` without TLS through `ui.PlainHTTP` carries the cookie `flash` holding a flash
- **THEN** the answer is a 204 with `Cache-Control: no-store`

#### Scenario: Prefetch with a cookie the program did not write
- **WHEN** a prefetch of `/items` carries the cookie `flash` with the value `success%3ASaved` and no tag
- **THEN** it is answered with the page, which reads no flash and deletes the cookie

#### Scenario: The data request of a view fetched ahead
- **WHEN** the page data request of `/posts/3`, a page with a view, carries `X-Templstack-Prefetch: 1` and the cookie `flash` with a flash this process sealed; then the click's request, unmarked, carries the same cookie; then a prefetch carries no cookie
- **THEN** the first is a 204 with `Cache-Control: no-store` only, no body, no cookie set and no `X-Templstack-Page`, and neither the page function nor a read ran; the second shows the page with the flash and sets one cookie; the third is a 200 with the frame document (`X-Templstack-View: 1`) (`ui` `TestFlashPrefetchDeclinedDataRequest`)

### Requirement: A page that shows a flash is not stored
A page whose render called `ui.Flashed` and got a flash SHALL answer
`Cache-Control: private, no-store`, replacing a `Cache-Control` the
application set before. A call that got none SHALL leave `Cache-Control` as
it was. A failure the framework answers, a 422 page that shows a flash too,
SHALL be `no-store` instead ("Every failure answer is no-store" of `routing`).

#### Scenario: Public cache rule
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page reads a flash
- **THEN** the answer carries `Cache-Control: private, no-store` only

#### Scenario: No flash waiting
- **WHEN** a layout calls `ui.Flashed(ctx)` and the request carries no flash
- **THEN** the page keeps `Cache-Control: private, no-cache`

#### Scenario: A flash shown by a 422 page
- **WHEN** a form's function sets a flash and returns `ui.Invalid` for a document submission, and the page rendered again reads it
- **THEN** the 422 page shows the flash and carries `Cache-Control: no-store` (`ui` `TestFlashOfARender`)

### Requirement: An answer that carries a flash is not stored
An answer that sets the cookie `flash`, its deletion included, or carries
`X-Templstack-Flash` SHALL answer `Cache-Control: private, no-store`,
replacing a `Cache-Control` a rule, a middleware or the application set
before, so no shared cache hands one visitor's flash to another. A failure the
framework answers SHALL be `no-store` instead, whether it carries a flash or
not ("Every failure answer is no-store" of `routing`).

#### Scenario: Flash cookie under a public rule
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page sets a flash, then renders `ui.Redirect("/next")` or renders without reading it
- **THEN** the answer carries the cookie `flash` and `Cache-Control: private, no-store` only

#### Scenario: Flash header under a public rule
- **WHEN** a procedure sets a flash and returns a result
- **THEN** the 200 carries `X-Templstack-Flash` and `Cache-Control: private, no-store` only

### Requirement: Where a flash does not reach
Outside development mode the flash's cookie SHALL be `Secure` with the
`__Host-` prefix, so a page served over plain HTTP gets no flash by cookie;
the flash event needs no cookie. A handler wrapped in `ui.PlainHTTP` SHALL
get its flash by cookie over plain HTTP: there the cookie is `flash` without
`Secure`. A flash cookie that no render reads within 60 seconds SHALL be
gone.

#### Scenario: Plain HTTP in production
- **WHEN** a program without `TEMPLSTACK_DEV` is served over plain HTTP and a function sets a flash before a redirect
- **THEN** the browser drops the cookie and the next render reads no flash

#### Scenario: Event over plain HTTP in production
- **WHEN** a program without `TEMPLSTACK_DEV` is served over plain HTTP and a form's function sets a flash and calls `cx.Stay()` for a runtime submission
- **THEN** the answer carries `X-Templstack-Flash` and the page gets `templstack:flash`

#### Scenario: Plain HTTP declared
- **WHEN** a program without `TEMPLSTACK_DEV` serves `ui.PlainHTTP(h, "lan.example")` over plain HTTP and a function sets a flash before a redirect
- **THEN** the redirect sets `flash` without `Secure`, the destination's render reads the flash, and its answer deletes `flash`

#### Scenario: Flash never read
- **WHEN** the destination of a redirect does not call `ui.Flashed` and the visitor opens another page two minutes later
- **THEN** that page reads no flash

### Requirement: A sealed flash cookie
The value of the flash's cookie SHALL be the percent-encoding of
`kind:text`, its expiry and a tag, each after a separator that none of them
can hold. The tag SHALL be a message authentication code of the cookie's
name as sent, the encoded flash and the expiry, under the flash's key. A
tag made for `flash` SHALL NOT verify for `__Host-flash`, nor the reverse.
The value with its name SHALL fit the framework's bound of a cookie for the
longest flash allowed.

#### Scenario: Sealed value
- **WHEN** a form's function calls `ui.Flash(cx, "success", "Saved")` and `cx.Redirect("/items")` in development mode
- **THEN** the 303 sets `flash=success%3ASaved|`, the expiry's digits, `|` and 43 characters of unpadded base64url

#### Scenario: Longest flash
- **WHEN** a flash has a kind of 32 bytes and a text of 1024 bytes whose every byte is percent-encoded
- **THEN** the cookie `__Host-flash` with its sealed value is 3174 bytes, within the bound of 4000

#### Scenario: Planted by a test
- **WHEN** a test calls `uitest.Client.SetCookie("flash", "success:Saved")` and gets a page that calls `ui.Flashed`
- **THEN** the page reads kind `success` and text `Saved`

### Requirement: A sealed flash expires
The expiry SHALL be the decimal unix second at which the flash's life, 60
seconds after the cookie is written, ends. A value read after its expiry
SHALL read as no flash. A redirect that carries the flash on SHALL NOT seal
it again, so its expiry stays the first one.

#### Scenario: Expired flash
- **WHEN** a request carries a value this process sealed for `flash` 61 seconds earlier
- **THEN** `ui.Flashed(ctx)` returns two empty strings, the answer deletes the cookie, and a prefetch with it is answered with the page

#### Scenario: Carried by a redirect
- **WHEN** a redirect 30 seconds after the flash was sealed carries its cookie on to the destination
- **THEN** the redirect sets no cookie, and the destination shows the flash only within 60 seconds of the first seal

### Requirement: The test client reads the flash as the server
`uitest.Client.Cookie("flash")` SHALL return the flash as `kind:text` only
when `ui.Flashed` would read it from the same cookie, else `""`.

#### Scenario: Read by a test
- **WHEN** the jar of a `uitest.Client` holds the flash's cookie unsealed, or sealed for the other form of its name
- **THEN** `Client.Cookie("flash")` returns `""`, as `ui.Flashed` reads no flash

### Requirement: One key per process
Without a secret set by `ui.Secret`, the flash's key SHALL be 256 random
bits the process makes once: a flash cookie written by another process, or
by this program before a restart, SHALL read as no flash. With a secret,
the flash's key SHALL be the one derived from it: a flash written by a
process with the same secret SHALL read, one written under another secret
SHALL NOT. The handlers of one program SHALL share the key. The flash
header SHALL need no key.

#### Scenario: Flash of another process
- **WHEN** a redirect of one process sets a flash and the destination is rendered by another process of the same program, neither having called `ui.Secret`
- **THEN** the destination's render reads no flash and its answer deletes the cookie

#### Scenario: Two trees of one program
- **WHEN** a flash set before a redirect by one tree's handler reaches another tree's handler of the same program on the same host name
- **THEN** that handler's render reads the flash

#### Scenario: Replicas with one secret
- **WHEN** a redirect of one process sets a flash and the destination is rendered by another process, both having called `ui.Secret` with the same key
- **THEN** the destination's render reads the flash and its answer deletes the cookie

#### Scenario: Replicas with different secrets
- **WHEN** the two processes called `ui.Secret` with different keys
- **THEN** the destination's render reads no flash and its answer deletes the cookie

### Requirement: The program's secret
`ui.Secret(key)` SHALL set the program's secret and keep no reference to
key, so a later change to the caller's slice changes nothing. A key shorter than 32 bytes
SHALL be an error and leave the secret in force before the call as it was.
A later call SHALL replace the earlier secret. `ui.Secret` SHALL be safe to
call while requests are served. The framework SHALL read no environment
variable and no file for the secret.

#### Scenario: Short key
- **WHEN** a program calls `ui.Secret` with 31 bytes after an earlier call with 32 bytes
- **THEN** the call returns an error and a flash sealed under the earlier secret still reads

#### Scenario: Key changed by the caller
- **WHEN** a program calls `ui.Secret(key)` and then overwrites the bytes of `key`
- **THEN** a flash sealed after the change reads in another process that set the original bytes

### Requirement: Keys derived from the secret
The framework SHALL NOT use the secret itself as a key. Each use SHALL get
its own key derived from the secret: HMAC-SHA256 under the secret of a
label of the use. The flash's cookie SHALL be sealed with the key of the
label `templstack flash cookie`, computed once per call of `ui.Secret`.
The value, life and checks of the cookie SHALL be the same as with the key
of the process.

#### Scenario: Tag under the secret itself
- **WHEN** a request carries a flash cookie whose tag is made with the secret as the key
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

### Requirement: A page that showed a flash is marked
A page whose render got a flash from `ui.Flashed`, in a layout or in the page
itself, SHALL announce it with the attribute `data-templstack-flashed`, which
has no value, on the framework's script element, next to the head and frame
attributes. A page whose render called `ui.Flashed` and got none, and a page
whose render did not call it, SHALL NOT carry it. The attribute tells the
runtime that the next render of the same address shows no flash, so the next
navigation from the page is fetched (capability `url-state`, requirement "A
flash goes with the next navigation"). Where a layout shows the flash, the
frame digest of the render SHALL differ from the digest of the next render of
the same address, which shows none, so the layouts are replaced by that
navigation. The runtime SHALL read the attribute only from its own script
element, as it reads the other announcements.

#### Scenario: A layout's flash
- **WHEN** a layout that shows `ui.Flashed` around the page region renders a request that carries the flash `success`, `Saved`, and then one that carries none
- **THEN** the first page shows `Saved` and its script element carries `data-templstack-flashed`; the second carries neither a flash nor the attribute, and its frame digest differs from the first's (`ui` `TestFlashedPageMarked`)

#### Scenario: A flash the region reads
- **WHEN** a page reads `ui.Flashed` in its region, in a document whose layout does not, and the request carries a flash, and then no flash
- **THEN** the first page's script element carries `data-templstack-flashed` and the second's does not (`ui` `TestFlashedPageMarked`)

### Requirement: A flash survives a navigation shown as a document
A navigation request (`X-Templstack-Navigate: 1`), a view navigation included,
names the head digest of the page on screen in `X-Templstack-Head`. The server
SHALL render the page; when the render ended with status 200, without a
redirect, and the page's head digest differs from the header's (a page marked
`csr=false` has none), the answer SHALL be `204 No Content` with
`X-Templstack-Page: BUILD` and `Cache-Control: no-store`, no body, none of the
cookies the render set (those a middleware set before it and those of a
`ui.OncePerRequest` function stay), and the flash cookie the request carried
SHALL NOT be deleted, also when a middleware or the render read the flash. The
runtime loads the address as a document on that answer, whose render shows the
flash and deletes the cookie. Every other outcome (an error page, `ui.Fail`,
`ui.NotFound`, a redirect, a request without the header, the same head)
SHALL be answered as without the header, so a page a guard hides and a path
that names no page answer alike. A prefetch SHALL never be answered so: with a
flash waiting it is answered as "A page with a flash waiting is not fetched
ahead" says, else with the page, which its click compares. The header only makes
the answer shorter: it never changes what a visitor may read.

#### Scenario: A csr=false page
- **WHEN** a navigation to a `csr=false` page names a head digest and carries a flash cookie, as a `GET` and as a `HEAD`
- **THEN** each is a 204 with no body, no cookie, `X-Templstack-Page` and `Cache-Control: no-store`, the page ran once, and the document load that follows shows the flash and deletes its cookie (`ui` `TestFlashSurvivesNavigationToCSRFalse`)

#### Scenario: A page of another head
- **WHEN** a navigation to a page whose render sets the cookie `seen` names another head digest, with a flash cookie
- **THEN** the answer is that 204, without the cookie `seen` and without a deletion of the flash (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: The same head
- **WHEN** the navigation names the page's own head digest, with a flash cookie
- **THEN** the page is answered with the flash shown and the cookie deleted, as before (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: No head named
- **WHEN** a navigation names no head, with a flash cookie
- **THEN** the page is answered with the flash shown and the cookie deleted, as before (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: A prefetch
- **WHEN** a prefetch to either page names another head and carries no flash cookie
- **THEN** it is answered with the page, 200 with its body, and no flash is consumed (`ui` `TestFlashSurvivesNavigationToCSRFalse`, `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: A view navigation
- **WHEN** the page data request of a page with a view names another head and carries a flash cookie
- **THEN** the answer is the 204 of a `GET` navigation, with no body, no cookie, the build and `Cache-Control: no-store` (`ui` `TestFlashSurvivesViewNavigationToAnotherHead`)

#### Scenario: A failed page answers as without the header
- **WHEN** a navigation naming another head reaches a page that fails and the application's error page answers
- **THEN** the answer is the 500 with the error page and its `<script` (`ui` `TestCSRFalseErrorPageKeepsTheRuntime`)

#### Scenario: A page a guard hides and a path that names no page
- **WHEN** a navigation, with and without a head named, reaches a `csr=false` page its guard refuses with `ErrorPage(404)` and a path that names no page
- **THEN** both answers are the same status, body and headers; a page the guard lets through is answered 204 when a head is named (`ui` `TestRefusedCSRFalseNavigationAnswersAsUnknown`)

#### Scenario: Sign-out
- **WHEN** a visitor of `examples/gate` signs out by a procedure whose redirect leads to `/login`, a `csr=false` page, and the runtime fetches `/login` naming the head of `/` on screen
- **THEN** the fetch is a 204 with no body and `Cache-Control: no-store`, the document load of `/login` shows `Signed out.` once, and the next load does not (`examples/gate` `TestSignOutFlashInPlace`)
