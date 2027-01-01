# direct-uploads Specification

## Purpose

Lets a form's file fields go straight from the browser to object storage
through URLs the application presigns, so the bytes never pass through the
application: the application's hooks begin, sign, complete and abort an
upload, and the form's function receives a reference the framework sealed.

## Requirements

### Requirement: Stored file fields
A field of a form's input SHALL be allowed to be a `ui.StoredFile`, taking
one file, or a `[]ui.StoredFile`, taking every file of its input in order,
at the top level or in a nested struct, not in a row. Such a field SHALL be
filled only from uploads the runtime sent straight to storage. The zero
value SHALL mean no file, and a slice SHALL be empty, not nil, when none was
chosen. A form with stored fields only SHALL stay URL-encoded.

#### Scenario: One stored file
- **WHEN** a form with `Cover ui.StoredFile` is submitted in place after its file was uploaded
- **THEN** the function receives `Cover` with the `Ref` that `Begin` returned, and the name, type and size the browser declared

#### Scenario: No file chosen
- **WHEN** the same form is submitted with `Cover` empty
- **THEN** `Cover` is the zero value and the function runs

#### Scenario: Several files
- **WHEN** a form with `Files []ui.StoredFile` is submitted after two uploads of that input
- **THEN** `Files` holds both, in the order of the input

#### Scenario: No enctype
- **WHEN** a page renders the `Attrs` of a form whose only file fields are stored fields
- **THEN** the form has no `enctype`

### Requirement: The direct upload option
The option `ui.Direct(ui.DirectUpload{...})` SHALL give a form the hooks
`Begin`, `Complete`, `Abort` and the optional `Sign`. Creating a form SHALL
panic, naming it, for `Direct` without a stored field, a stored field
without `Direct`, `Direct` given twice or beside `UploadLimit` or a
`*multipart.FileHeader` field, and a nil `Begin`, `Complete` or `Abort`.

#### Scenario: Stored field without the option
- **WHEN** a program creates a form whose input has `Cover ui.StoredFile` and gives no `Direct`
- **THEN** it panics at start with a message naming the form and `ui.Direct`

#### Scenario: Option without a stored field
- **WHEN** a program creates a form with `Direct` whose input has no stored field
- **THEN** it panics at start naming the form

#### Scenario: Mixed with a multipart file field
- **WHEN** a form with `Direct` also has a `*multipart.FileHeader` field, or gets `UploadLimit`
- **THEN** it panics at start naming the form

#### Scenario: Missing hook
- **WHEN** `Direct` is given with `Begin`, `Complete` or `Abort` nil
- **THEN** it panics at start naming the form and the hook

#### Scenario: Stored file in a row
- **WHEN** a row struct has a `ui.StoredFile` field
- **THEN** creating the form panics, as for any struct in a row

### Requirement: Hook requests are form requests
The hooks SHALL be served at the form's own address with
`_upload=begin|sign|complete|abort` added to the query, as a POST: the
checks of a submission (cross-site and cross-origin 403, another build 412,
an unknown form 404, a bad key 400), then the page's middleware and the
page function, which SHALL name a page (404). A `_upload` given twice or
with another value SHALL be 400; a form without `Direct` 404. For a form declared with `ui.Action` the hooks SHALL be served at its action, with `_upload` added to its query, and at no other path (requirement "A form with an action is served at its address alone" of `forms`).

#### Scenario: Cross-site hook
- **WHEN** a hook request carries `Sec-Fetch-Site: cross-site`
- **THEN** it is answered 403 and no hook runs

#### Scenario: Refused by middleware
- **WHEN** the page's middleware answers a hook request itself
- **THEN** no hook runs

#### Scenario: Page that names no page
- **WHEN** a hook request goes to a path whose page function returns no page
- **THEN** it is answered 404 and no hook runs

#### Scenario: Unknown word
- **WHEN** a request has `_upload=start`, or `_upload` twice
- **THEN** it is answered 400

#### Scenario: Form without the option
- **WHEN** a request has `_upload=begin` for a form without `Direct`
- **THEN** it is answered 404

#### Scenario: A form with an action
- **WHEN** the `begin` hook of a form declared with `ui.Action("/")` is posted at `/other` and at `/`
- **THEN** at `/other` it answers as the hook of a form name nothing declares does, and at `/` it is not answered 404 (`ui` `TestActionUploadHooks`)

### Requirement: Hook requests are the runtime's
A hook request SHALL carry `X-Templstack-Request: 1`, else 403; SHALL be
`application/json`, else 415; SHALL have a body of at most 1 MiB, else 413;
and SHALL decode strictly as its word's object, an unknown member or a
value of another type being 400. A plain cross-site HTML form SHALL never
reach a hook.

#### Scenario: Without the header
- **WHEN** a hook request lacks `X-Templstack-Request: 1`
- **THEN** it is answered 403

#### Scenario: Wrong type
- **WHEN** a hook request is sent as `application/x-www-form-urlencoded`
- **THEN** it is answered 415

#### Scenario: Too large
- **WHEN** a hook request's body is over 1 MiB
- **THEN** it is answered 413

#### Scenario: Unknown member
- **WHEN** a begin request carries a member besides `field`, `name`, `type` and `size`
- **THEN** it is answered 400

### Requirement: Begin
A begin request SHALL name a stored field of the form, a file name of 1 to
255 bytes of UTF-8 without `/` or NUL, a type of at most 255 bytes of
printable ASCII and a size from 0 to 2^53-1, else 400: a request no browser
sends for a real file. A file name a real file can have and the server does
not take (a control character: tab, line break, C1, DEL; more than 255 bytes;
a lone surrogate, which the request's JSON escapes) SHALL be refused as the
requirement "A file name the server does not take" says, before `Begin`.
`Begin` SHALL then run with them; an `Invalid` error SHALL be a 422 with the
field errors, `cx.Fail` its status, another error or a panic a 500, logged.
Its success SHALL answer a begun token, the part size and count, the URLs, the
header and the collected header's name.

#### Scenario: Begin succeeds
- **WHEN** the runtime begins `photo.jpg` of 20 MiB and `Begin` returns parts of 8 MiB with three URLs
- **THEN** the answer is 200 with a token, `partSize` 8388608, `parts` 3 and the three URLs

#### Scenario: Begin refuses the file
- **WHEN** `Begin` returns `ui.Invalid("Cover", "must be an image")`
- **THEN** the answer is 422 `{"errors":{"Cover":"must be an image"}}` and no byte is uploaded

#### Scenario: Field that is no stored field
- **WHEN** a begin request names `Title`, a text field
- **THEN** it is answered 400 and `Begin` does not run

#### Scenario: A request no browser sends
- **WHEN** a begin request has no name, a name with `/` or NUL, a name of invalid UTF-8, a field that is a text field or has a lone surrogate, a type that has a lone surrogate or is over 255 bytes, a negative size, no object, a member besides the four or bad syntax, also with a name a tab makes unfit
- **THEN** it is answered 400 and `Begin` does not run (`ui` `TestBeginWordsFileNames`, `TestDirectBegin`)

### Requirement: What Begin may return
`Begin`'s answer SHALL be a 500, logged, when its `Ref` is not 1 to 1024
bytes of UTF-8 without control characters, its part size is negative,
its URL count is not the part count (without `Sign`) or above it (with
`Sign`), a header is no token, forbidden to browsers, the framework's
(`X-Templstack-*`), repeated or one of
more than 32, or the collected header is not a token of at most 64 bytes.

#### Scenario: Too many URLs
- **WHEN** `Begin` without `Sign` returns two URLs for a file of three parts
- **THEN** the answer is 500 and the failure is logged

#### Scenario: Forbidden header
- **WHEN** `Begin` returns the header `Cookie`
- **THEN** the answer is 500

### Requirement: URLs of the parts
Every URL `Begin` or `Sign` returns SHALL be absolute, at most 8 KiB,
without user information or a fragment, and https; http SHALL be allowed
only for a loopback host or a plain HTTP page, decided as for cookies:
development mode, or a request without TLS through `ui.PlainHTTP`. Any
other URL SHALL be a 500, logged, so the runtime never sends a byte to it.

#### Scenario: Another scheme
- **WHEN** `Begin` returns `ftp://store.example/a` or `javascript:alert(1)`
- **THEN** the answer is 500

#### Scenario: User information
- **WHEN** `Begin` returns `https://user:pass@store.example/a`
- **THEN** the answer is 500

#### Scenario: Plain http on an https page
- **WHEN** a hook request over TLS gets `http://store.example/a` from `Begin`
- **THEN** the answer is 500

#### Scenario: Behind a proxy that ends TLS
- **WHEN** a hook request without TLS, not let through by `ui.PlainHTTP`, gets `http://store.example/a` from `Begin`
- **THEN** the answer is 500, as the page is https

#### Scenario: A plain HTTP page
- **WHEN** a hook request without TLS through `ui.PlainHTTP`, or in development mode, gets `http://store.example/a` from `Begin`
- **THEN** the answer is 200

### Requirement: Sign
A sign request SHALL carry a begun token of the form and 1 to 100 unique
part numbers, each from 1 to the part count, else 400; a form without
`Sign` SHALL answer 404. Its answer SHALL be the URLs in the order asked; a
count other than asked or a URL outside the URL rule SHALL be a 500,
logged.

#### Scenario: More URLs
- **WHEN** the runtime asks URLs for parts 17, 18 and 19 of a begun upload of 640 parts
- **THEN** `Sign` gets the reference and `[17 18 19]` and the answer holds three URLs

#### Scenario: Part out of range
- **WHEN** a sign request asks part 0, a part above the count, or the same part twice
- **THEN** it is answered 400

### Requirement: Complete
A complete request SHALL carry a begun token of the form whose field is
still a stored field and, with a collected header, exactly one tag per
part, each 1 to 256 bytes of printable ASCII, or none without one, else
400. `Complete` SHALL then run with the reference and the tags in part
order; its success SHALL answer a stored token and its expiry.

#### Scenario: Complete succeeds
- **WHEN** every part of an upload of three parts answered with an `ETag`
- **THEN** `Complete` gets the three tags in part order and the answer carries a stored token

#### Scenario: Tag count
- **WHEN** a complete request carries two tags for an upload of three parts
- **THEN** it is answered 400 and `Complete` does not run

#### Scenario: Complete refuses
- **WHEN** `Complete` returns `ui.Invalid("Cover", "is larger than 5 GiB")`
- **THEN** the answer is 422 with that error

### Requirement: Abort
An abort request SHALL carry 1 to 1000 tokens, one per value a submission
can carry, else 400. `Abort` SHALL run once for each distinct token that
opens as a begun token of the form's instance, in order; one that does not
open SHALL be skipped, a panic logged and the rest run. The answer SHALL be
204, whatever `Abort` does: a `cx.Fail` or a `cx.Redirect` in it SHALL change
nothing and SHALL NOT be logged, and the `Abort` of every later token SHALL
still run. `Abort` SHALL never run for a stored token, but MAY run for an
upload already completed, whose begun token still opens.

#### Scenario: Mixed tokens
- **WHEN** an abort request carries a begun token, a forged one and another begun token, and the first `Abort` panics
- **THEN** `Abort` runs for both begun tokens and the answer is 204

#### Scenario: A token repeated
- **WHEN** an abort request carries one begun token 1000 times
- **THEN** `Abort` runs once

#### Scenario: Abort fails or redirects
- **WHEN** an abort request carries three begun tokens whose `Abort` calls `cx.Fail(403)` for the first, `cx.Redirect("/signin")` for the second and nothing for the third
- **THEN** `Abort` runs for all three in order, the answer is 204 with no body and no `Location`, and nothing about the abort is logged (`ui` `TestDirectAbortAnswersNoContent`)

### Requirement: A file of too many parts
When the declared size makes more than 10000 parts of the part size `Begin`
answered, the begin request SHALL be answered 422 with the field error
`is too large`, not logged, after `Abort` ran once for the `Ref`: the size
is the visitor's claim. It is told before the rules of URLs, headers and the
collected header.

#### Scenario: A size over 10000 parts
- **WHEN** `Begin` answers a part size of 1 for a file declared as 20000 bytes
- **THEN** `Abort` runs for its `Ref` and the answer is 422 with `is too large` on the field

### Requirement: Begin's answer refused after the upload was made
When the framework refuses `Begin`'s answer for any rule but its `Ref`,
`Abort` SHALL run once with that `Ref` before the answer: the
application may have created the upload at the store.

#### Scenario: A bad URL
- **WHEN** `Begin` returns the `Ref` `made` and the URL `ftp://store.example/a`
- **THEN** `Abort` runs for `made` and the answer is 500

### Requirement: Sealed references
The framework SHALL seal the reference with the field, the declared file
and a 24-hour expiry in a token of at most 8 KiB, tagged with HMAC-SHA256
over the form's name, the instance's key and the token's text, under a key
derived from `ui.Secret`, one for a begun upload and another for a stored
file. A token SHALL open only for its own form, instance, field and kind,
with its tag intact and before its expiry.

#### Scenario: Altered token
- **WHEN** a complete request carries a token with a changed tag or payload
- **THEN** it is answered 400

#### Scenario: Begun token as stored
- **WHEN** a submission carries a begun token as a field's value
- **THEN** the field error is `needs JavaScript to upload`

#### Scenario: Stored token as begun
- **WHEN** a complete or abort request carries a stored token
- **THEN** complete answers 400 and abort runs no hook

#### Scenario: Another form or field
- **WHEN** a stored token sealed for `Cover` is sent as `Files`, or to another form
- **THEN** it does not open

#### Scenario: Another instance
- **WHEN** an upload begun under `_key=7` is completed under `_key=8`, or its stored token submitted there
- **THEN** complete answers 400 and the submission gets the field error `needs JavaScript to upload`

#### Scenario: Shared secret
- **WHEN** two processes called `ui.Secret` with one key and one begins an upload
- **THEN** the other completes it, and receives its submission

### Requirement: Stored tokens in a submission
A submission SHALL carry each stored file as its stored token, the value of
the field's name. A token that opens SHALL fill the field; an expired one
SHALL be the field error `expired: choose the file again`; any other value
that is not empty SHALL be the field error `needs JavaScript to upload`. A
field error SHALL keep the function from running.

#### Scenario: Expired
- **WHEN** a submission carries a stored token sealed more than 24 hours ago
- **THEN** the answer is 422 with `expired: choose the file again` for the field

### Requirement: One reference once per submission
A reference SHALL fill at most one stored file of a submission: given again,
in the same field or another, it SHALL be the field error
`needs JavaScript to upload`, the fields taken in order of their paths.

#### Scenario: A reference twice
- **WHEN** a submission carries one stored token twice as `Files`
- **THEN** the answer is 422 with that error for `Files`, and the function does not run

### Requirement: Declared file names
A begin request's file name SHALL be a base name without control
characters: one holding `/` or a control character SHALL be 400, and the
runtime SHALL show a begin 400 as the field error of a `begin` that got no answer:
the text the page's table carried for the field, and `could not be uploaded`
without one ("The page carries the words of a file not uploaded").

#### Scenario: A path in the name
- **WHEN** a begin request declares the name `a/b.png` or `a\n.png`
- **THEN** it is answered 400 and `Begin` does not run

### Requirement: Stored files without JavaScript
A browser without JavaScript SHALL send a stored field's file name as its
value: the answer SHALL be the page again with status 422 and the field
error `needs JavaScript to upload`, and the function SHALL not run. An empty
value SHALL be no file and the function SHALL run.

#### Scenario: File chosen without JavaScript
- **WHEN** a document submission sends `Cover=photo.jpg`
- **THEN** the page renders again with status 422 and `Cover`'s error `needs JavaScript to upload`

#### Scenario: Nothing chosen without JavaScript
- **WHEN** a document submission sends `Cover=`
- **THEN** the function runs with a zero `Cover`

### Requirement: Uploads at submit
At a submit in place, the runtime SHALL begin each chosen file of a stored
field, in form order, then PUT its parts to the URLs, at most 4 parts in
flight across files, with the answer's header, without cookies, refusing an
answer reached by a redirect, then complete it, then send the form
URL-encoded with each file replaced by its stored token.

#### Scenario: Upload of several parts
- **WHEN** a form with a stored field is submitted with a file of 3 parts
- **THEN** the runtime sends begin, three PUTs of the parts' bytes, complete, then the submission with the stored token, and the application receives no file byte

#### Scenario: Begin refuses
- **WHEN** begin answers 422
- **THEN** the errors show as for a submission, the uploads begun are aborted and no submission is sent

### Requirement: Progress of direct uploads
`Progress`, `Sent` and `Total` SHALL follow the uploads: `Total` the bytes
of the files to upload, `Sent` the bytes of finished parts plus the bytes
sent of parts in flight, a retried part's count starting again; after the
uploads `Sent` SHALL equal `Total` until the submission ends.

#### Scenario: Progress reaches 1
- **WHEN** every part of a file was uploaded
- **THEN** `Progress()` is 1 while the submission's answer loads

### Requirement: Retries of a part
A part SHALL be tried again up to 3 times, waiting 1, 2 and 4 seconds, after
a network error, a 5xx, 408 or 429, or 60 seconds without upload progress.
A 403 SHALL get one fresh URL through `Sign` when the form has it and one
more try. Any other status, or a try beyond these, SHALL fail the part for
good.

#### Scenario: Part fails once
- **WHEN** a PUT is answered 500 and its next try 200
- **THEN** the upload goes on and the submission succeeds

#### Scenario: Redirected part
- **WHEN** a PUT's answer was reached through a redirect
- **THEN** the part fails for good at once, without another try

#### Scenario: Expired URL
- **WHEN** a PUT is answered 403 on a form with `Sign`
- **THEN** the runtime asks sign for that part and tries again with the new URL

### Requirement: Failed uploads
A part that failed for good, a collected header the answer lacks, a 400 of
sign or complete, or a `begin`, `sign` or `complete` that got no answer
("Hook requests have a time limit") SHALL abort the uploads begun and not
completed, show the field error of that file, leave `Failed()` empty, send no
submission and dispatch no `templstack:error`. The field error SHALL be the
text `begin` answered for that file (`failed`), and the text the page's table
carried for the field ("The page carries the words of a file not uploaded")
where no `begin` answer brought one, the English `could not be uploaded` where
there is neither. A missing collected header SHALL also log a console error
that names it and the storage's CORS setting that exposes it. A hook that was
answered is not one of these: it keeps its outcome ("An answered hook keeps
its outcome").

#### Scenario: Part fails for good
- **WHEN** a PUT is answered 500 four times
- **THEN** the field shows `could not be uploaded` and one abort request is sent

#### Scenario: Header not exposed
- **WHEN** a PUT answers 200 without the collected `ETag`, which the storage's CORS does not expose
- **THEN** the field shows `could not be uploaded` and the console names `ETag` and the CORS fix

#### Scenario: A hook without an answer
- **WHEN** a `begin`, a `sign` or a `complete` has no answer for 30 seconds, and another one fails at the network
- **THEN** each ends the submission with the file's field error (the text `begin` answered, or `could not be uploaded` for a `begin`), `Failed()` empty, no `templstack:error`, no submission, and the uploads begun aborted (`browser` `formDirect.limit.test.mjs`: `a begin without an answer fails its file at 30 s, as a part that failed for good`, `a sign ...`, `a complete ...`, and `a begin that fails at the network fails its file`, `a sign ...`, `a complete ...`)

#### Scenario: A begin without an answer shows the table's words
- **WHEN** the page's table carried the words `falhou` for `Cover` and the `begin` of its file has no answer for 30 seconds
- **THEN** the field's error is `falhou`, and a `complete` without an answer after a `begin` that answered `não pôde ser enviado` shows that text (`browser` `formDirect.texts.test.mjs`: `a begin without an answer shows the words the page's table carried`, `begin's answer replaces the table's words`)

#### Scenario: No words for the field
- **WHEN** the table carried words for another form and for another field of the form, and a `begin` has no answer
- **THEN** the field's error is `could not be uploaded` (`browser` `formDirect.texts.test.mjs`: `another form's or field's words are not taken: the English default`)

### Requirement: Cancel and leaving during uploads
`f.Cancel()` or the page's release during uploads SHALL stop every request
and wait, and send one abort request with the tokens begun and not
completed, with `keepalive` when it fits 64 KiB and what the runtime's other
`keepalive` requests under way leave of its one budget (lasting calls, the
live connection's detach), and without it otherwise. Completed uploads SHALL
be kept for reuse.

#### Scenario: Cancel
- **WHEN** the visitor cancels while parts are in flight
- **THEN** the PUTs stop, one abort request is sent, `Pending()` becomes false and `Failed()` stays empty

#### Scenario: Abort over the limit
- **WHEN** the abort request's body is over the direct-upload limit for `keepalive`
- **THEN** it is sent once, without `keepalive` (`browser` `form.direct.test.mjs`)

### Requirement: Reuse after a failed submission
After a 422 of the submission, a file whose stored token expires more than
10 minutes later SHALL not be uploaded again on the next submit; after a
success or a stay the tokens SHALL be dropped, so each successful
submission carries fresh references.

#### Scenario: Validation failure after upload
- **WHEN** a submission after uploads answers 422 for `Title` and the visitor submits again
- **THEN** no begin or PUT is sent for the same file and the submission carries the same stored token

### Requirement: Shared limits of direct uploads
The messages and limits of direct uploads SHALL be pinned for both sides in
`browser/testdata/direct.json`, which the server's and the runtime's tests
read.

#### Scenario: Both sides read the messages
- **WHEN** the tests of both sides run
- **THEN** each finds its messages and limits equal to the table's

### Requirement: The application words the problems of stored files
The field errors of a stored file field SHALL be `ui.Problem`s worded by the
function of `ui.ProblemText` (capability `forms`, requirement "The application
words a form's problems"), each with an English default: `ui.UploadNeedsScript`
(`needs JavaScript to upload`) for a value that is no stored token,
`ui.UploadExpired` (`expired: choose the file again`) for an expired token,
`ui.UploadFailed` (`could not be uploaded`) for a file the browser could not
upload or whose name begin does not take, and `ui.UploadTooLarge` (`is too
large`) for a file that would take more parts than the limit. The first two
SHALL be worded where the submission is read, for the form's name, like any
problem of the submission. The begin answer SHALL carry the worded
`ui.UploadFailed`, for the field of the file and the request of begin, as the
member `failed`; the browser SHALL show that text as the field error when a
file fails after begin (a part that fails for good, a redirect, sign's 422) and
SHALL show, when the answer holds none, and for a begin that got no answer and
for begin's own 400 (a request no browser sends for a real file), the text the
page's table carried for the field ("The page carries the words of a file not
uploaded") or, without one, its own constant `could not be uploaded`
(`uploadFailed`). begin's 422 for a file name the server does not take SHALL word
`ui.UploadFailed` the same way, and begin's 422 for a file of too many parts
SHALL word `ui.UploadTooLarge`, and the browser SHALL show each at the field. A
panic in the function SHALL leave the default text, the answer and the abort of
the upload as they are without a function, and SHALL be reported to `OnError`
as a `Failure` of kind `form` with the form's name and the status of the answer
(200 for begin's answer, 422 for its 422, 0 while a page renders the words of
the form: "A page words a direct form as that form").

#### Scenario: A file name and an expired token
- **WHEN** a submission sends `Cover=photo.jpg`, and another sends a stored token that expired, both with `lang=pt` and a function that words Portuguese
- **THEN** each answer is 422 with the Portuguese text of `UploadNeedsScript` and of `UploadExpired` for `Cover` (`ui` `TestProblemTextWordsUploads`)

#### Scenario: Begin carries the text of a failed upload
- **WHEN** begin accepts a file with `lang=pt` and then without the cookie
- **THEN** the answer's `failed` is the Portuguese text of `UploadFailed` and then `could not be uploaded`, and the function was told the form `formsDirect` and the field `Cover` each time (`ui` `TestProblemTextWordsUploads`)

#### Scenario: A file over the part limit
- **WHEN** begin is asked for a file that would take more parts than the limit, with and without `lang=pt`
- **THEN** the answer is 422 with the Portuguese text, then `is too large`, for `Cover`, and the function was told the form `formsDirectNoSign` and `UploadTooLarge` each time (`ui` `TestProblemTextWordsTooLarge`)

#### Scenario: A file name the server does not take
- **WHEN** begin is asked for a file named with a tab, with a function that words Portuguese for the request, and again for a request it leaves alone
- **THEN** the answer is 422 with the Portuguese text of `UploadFailed` for the field, then `could not be uploaded` (`ui` `TestBeginWordsFileNames`)

#### Scenario: The browser shows the worded text
- **WHEN** a part fails for good after begin answered `failed` as `não pôde ser enviado`, and in another page sign answers 422
- **THEN** the field's error is that text, and `failed()` is empty (`browser/test/form.direct.test.mjs`: `a failed file shows the text its begin answered`)

#### Scenario: The browser's constant
- **WHEN** begin answers no `failed` and a part fails for good, or begin answers 400, on a page whose table carries no words for the field
- **THEN** the field's error is `could not be uploaded`, the constant the shared table of limits holds (`browser/test/form.direct.test.mjs`: `a part that fails four times ends as the field's error and aborts`, `a begin 400 is the field's error`, `the limits and the message are the shared table's`)

#### Scenario: A panic in begin
- **WHEN** the function panics while begin answers for a file of normal size and for one of too many parts
- **THEN** each answer and each abort are those given without a function, and `OnError` was told two failures of kind `form` and name `formsDirectNoSign`, with the statuses 200 and 422 (`ui` `TestProblemTextPanicBegin`)

### Requirement: A file name the server does not take
A begin request for a stored field of the form whose file name has a control
character (tab, line break, C1 control, DEL), is over 255 bytes, or has a lone
surrogate SHALL be answered 422 with the field error
`ui.UploadFailed` at that file's field, worded by `ui.ProblemText` for the
request (the English default `could not be uploaded` when none is set), before
`Begin` runs, and not logged. The browser SHALL show the text at the field,
upload nothing and leave the form usable.

#### Scenario: Names a real file can have
- **WHEN** begin is asked for files named with a tab, a line break, a C1 control, a DEL, 256 bytes or a lone surrogate, for `Cover` and for `Files`, with and without a function that words Portuguese for the request
- **THEN** each answer is 422 with the field error `UploadFailed` at that field, in Portuguese for the request the function words and `could not be uploaded` otherwise, and `Begin` does not run (`ui` `TestBeginWordsFileNames`)

#### Scenario: The browser shows it
- **WHEN** a visitor submits a form with a file named `a<tab>b.png` or `a<line break>b.png` and begin answers 422 with `{"errors":{"Files":"não pôde ser enviado"}}`
- **THEN** the runtime sent the name as the JSON escapes, sent only the begin request, and the form's answer is that error at `Files` (`browser/test/formDirectNames.test.mjs`: `a begin 422 for "a\tb.png" is the field's worded error`, `a begin 422 for "a\nb.png" is the field's worded error`)

### Requirement: Hook requests have a time limit
Each request of the hooks `begin`, `sign` and `complete` SHALL have a time
limit, from its send until its answer is read whole: the form's `HookLimit`,
30 seconds when it declares none ("A form's direct uploads declare how long
their hooks wait"), whatever `ui.TimeLimit` the form declares. A hook with no
answer SHALL fail its file as "Failed uploads" says, with no `templstack:error`
and `Failed()` empty; a hook with no answer is one whose limit passed, whose
request failed at the network, or whose 200 answer's body the network cut. Past
the limit the request SHALL be aborted. In every case the uploads begun and not
completed SHALL be aborted at the server through one abort request (none after
a `begin` that begun nothing), no submission SHALL be sent and `Pending()`
SHALL end. A hook whose limit passed SHALL NOT be sent again by its
submission; a read-ahead `sign` lost at the network SHALL be asked again by the
next try of a part that needs URLs, one `sign` per file being under way at a
time. A `sign` the runtime asked ahead, for a part that is not yet to be put,
SHALL keep its failure until the part that needs it: the other parts go on, and
then the file fails, a lapsed `sign` not sent again. A lapse SHALL belong to
its submission: the next submission of the form sends its hooks. An answer
within the limit SHALL win and clear its timer. The visitor's cancel and the
page's release, also a failure that arrives after them, SHALL end a waiting
hook silently, with its timer cleared; a second submission while one is
pending is dropped and SHALL leave the first's hook waiting; the
abort hook SHALL have no limit and no signal, so that it outlives the page. The
parts of a file SHALL keep their 60 seconds without upload progress ("Retries
of a part") under any hook limit.

#### Scenario: A hook without an answer
- **WHEN** a `begin`, a `sign` or a `complete` request has no answer
- **THEN** nothing happens at 29.999 seconds; at 30 seconds `Pending()` is false, `Failed()` is empty, the file's field shows its error, no `templstack:error` is dispatched, no timer is left, the hook was sent once, and the uploads begun are aborted (no abort after a `begin`) (`browser` `formDirect.limit.test.mjs`: `a begin without an answer fails its file at 30 s, as a part that failed for good`, `a sign ...`, `a complete ...`)

#### Scenario: A hook answered in time
- **WHEN** the `begin` is answered 100 ms before its limit
- **THEN** `sign` and `complete` follow, no timer is left, and nothing fails when the limit passes (`browser` `formDirect.limit.test.mjs`: `a hook answered just before its limit goes on and leaves no timer`)

#### Scenario: A release while a hook waits
- **WHEN** the page is released while the `complete` request waits
- **THEN** the timer is cleared, an abort request is sent, with no signal, and nothing is reported when the limit passes (`browser` `formDirect.limit.test.mjs`: `a release while a hook waits is silent, also after its limit's moment; the abort hook has no limit`)

#### Scenario: A cancel while a hook waits
- **WHEN** the visitor cancels while the `complete` request waits, and the limit's moment passes
- **THEN** `Pending()` is false, `Failed()` and the field's error are empty, nothing is reported and the hooks sent are `begin`, `sign`, `complete`, `abort` (`browser` `formDirect.limit.test.mjs`: `a cancel while a hook waits is silent, also after its limit's moment`)

#### Scenario: A second submission while a hook waits
- **WHEN** the form is submitted again while its first submission waits in `begin`, in `sign` or in `complete`, and then again after a cancel
- **THEN** the second is dropped: the first hook is not aborted, nothing more is sent and it finishes as answered; after a cancel the first hook's request is aborted with no field error, no event and `Failed()` empty, and the new submission sends its own hooks (`browser/test/formDirect.answers.test.mjs`)

#### Scenario: A failure after a cancel or the page hidden
- **WHEN** the `complete` request fails at the network after the visitor cancelled, and in another page after the page was hidden
- **THEN** nothing is shown or reported, and one abort is sent (`browser` `formDirect.answers.test.mjs`: `a network failure that arrives after a cancel stays silent`, `a network failure that arrives after the page is hidden stays silent`)

#### Scenario: A sign ahead
- **WHEN** a file of five parts is uploaded, the `sign` for the fifth is asked ahead while the first four upload, and it has no answer
- **THEN** at 30 seconds the submission is still under way and `Failed()` is empty; once the first four parts are put the file fails with its field error, one abort is sent and `sign` was sent once (`browser` `formDirect.limit.test.mjs`: `a read-ahead sign past its limit is not sent again: the part that needs it fails its file`)

#### Scenario: A sign ahead lost at the network
- **WHEN** the `sign` asked ahead for the fifth part fails with a network error while the first four parts wait, and they are then put
- **THEN** the part that needs it asks again, the hooks sent are `begin`, `sign`, `sign`, `complete`, and the submission succeeds (`browser` `formDirect.limit.test.mjs`: `a read-ahead sign that fails with a network error is sent again by the part that needs it`)

#### Scenario: A sign in the middle of a file
- **WHEN** a `sign` that a part needs has no answer
- **THEN** at 30 seconds the file fails with its field error, and the hooks sent are `begin`, `sign`, `abort` (`browser` `formDirect.limit.test.mjs`: `a sign past its limit in the middle of a file fails its file, sent once`)

#### Scenario: The lapse is the submission's
- **WHEN** a `sign` passed its limit and failed the file, and the form is submitted again with its hooks answered
- **THEN** the second submission succeeds with no lapse kept, and the hooks sent are `begin`, `sign`, `abort`, `begin`, `sign`, `complete` (`browser` `formDirect.limit.test.mjs`: `after a sign past its limit failed the uploads, a new submission of the form succeeds`)

#### Scenario: Two files
- **WHEN** the `complete` of the first of two files has no answer while a part of the second is in flight
- **THEN** at 30 seconds the part is aborted, the first file's field shows its error, the second's none, and one abort request carries both begun tokens (`browser` `formDirect.answers.test.mjs`: `one file's hook without an answer aborts the other's parts; one abort carries both uploads`)

#### Scenario: No timer outlives a hook
- **WHEN** a hook's fetch ignores the abort of a released page, or 50 submissions with direct uploads are made
- **THEN** no timer is left after the release, and no abort listener is left on the page (`browser` `formDirect.limit.test.mjs`: `no timer outlives its page, also when a hook's fetch ignores the abort`, `no abort listener is left after 50 submissions with direct uploads`)

#### Scenario: A part keeps its 60 seconds
- **WHEN** the hooks of a form declared with a hook limit of 1000 ms are answered and a part makes no progress
- **THEN** the part has its stall timer of 60 seconds and no timer of 1000 ms is live (`browser` `formDirect.limit.test.mjs`: `a part keeps its 60 s without progress under a hook limit`)

### Requirement: An answered hook keeps its outcome
A hook of `begin`, `sign` or `complete` that is answered SHALL keep its
outcome, however long it took within its limit: a 400 SHALL be the field error
of its file as "Failed uploads" says; a 422 SHALL show the errors it carries
(the `sign`'s the field error of its file) and abort the uploads begun; a 412
SHALL fail the submission with `Failed()` `stale page`, or `visitor changed` for
the refusal of another visitor's page (capability `browser-runtime`, "A refused
act fails as visitor changed"); any other status
`status N`; a 2xx whose body is no JSON object, or lacks what the hook
answers, `malformed response`, each as a failed submission with
`templstack:error`. A redirect (a 3xx, such as an authentication proxy's to a
sign-in page) SHALL be an answer: the three hooks SHALL be sent with
`redirect: "manual"`, and one answered with a redirect SHALL fail the
submission with `Failed()` `redirect refused`, `templstack:error` of kind
`form`, the form's name, status 0 and reason `redirect refused`, and the
uploads begun aborted. The `abort` hook SHALL keep `redirect: "error"`: nobody
reads its answer.

#### Scenario: A hook answered with a redirect
- **WHEN** the `begin`, the `sign` or the `complete` is answered with a redirect
- **THEN** `Pending()` is false, `Failed()` is `redirect refused`, the field's error is empty, one `templstack:error` `{ kind: "form", name: "post", status: 0, reason: "redirect refused" }` is dispatched, the uploads begun are aborted (no abort after a `begin`), the three hooks were sent with `redirect: "manual"` and the abort with `"error"` (`browser` `formDirect.answers.test.mjs`: `a begin answered with a redirect fails the submission: redirect refused, with the event`, `a sign ...`, `a complete ...`)

#### Scenario: A 200 whose body the network cuts
- **WHEN** the body of the 200 answer of a `begin`, a `sign` or a `complete` fails at the network while it is read
- **THEN** the file fails with its field error as for a hook without an answer (`browser` `formDirect.answers.test.mjs`: `a begin whose 200 body the network cuts fails its file`, `a sign ...`, `a complete ...`)

#### Scenario: A 200 that is no object
- **WHEN** the answer of a `complete` is a 200 whose body is `{` or the number 5
- **THEN** `Failed()` is `malformed response` and the field's error is empty (`browser` `formDirect.answers.test.mjs`: `a 200 whose body is no JSON, or no object, stays malformed`)

#### Scenario: Another status
- **WHEN** the `begin` is answered 500
- **THEN** `Failed()` is `status 500` and the field's error is empty (`browser` `form.direct.test.mjs`: `a hook's 500 is failed()`)

#### Scenario: A 400 and a 422 of begin
- **WHEN** the `begin` is answered 400, and in another submission 422 with errors
- **THEN** the first is the field's error and the second shows its errors, with the uploads begun aborted (`browser` `form.direct.test.mjs`: `a begin 400 is the field's error`, `a begin 422 shows its errors and aborts the uploads begun`, `a complete 422 shows its errors`)

#### Scenario: A hook of another visitor's page
- **WHEN** a hook is refused because the page is of another visitor
- **THEN** `Failed()` is `visitor changed` (`browser/test/visitor.test.mjs`: `a refused upload hook fails as visitor changed, and nothing else happens`)

### Requirement: A form's direct uploads declare how long their hooks wait
`ui.DirectUpload` SHALL take an optional `HookLimit time.Duration`: how long the
browser waits for the answer of each `begin`, `sign` and `complete` of the
form's uploads ("Hook requests have a time limit"). `0` SHALL be the default,
30 seconds, `ui.NoLimit` no limit, and any other value from 1 ms to 2^31-1 ms
in whole milliseconds rounded down, as `ui.TimeLimit` takes it; another value
SHALL panic while the form is declared, naming the form and
`ui.DirectUpload's HookLimit` with the value, and the form SHALL NOT be
registered. `ui.TimeLimit` of the form SHALL set the wait for the form's own
answer only. The limit SHALL travel as the tenth member of the form's marker
`data-ts-form` and of its descriptor, in whole milliseconds from 1 to 2^31-1,
`0` for `ui.NoLimit` and never a negative number, after the time limit and the
action, which SHALL be `null` when the form declares none; the default SHALL
write nothing, so that a form without a hook limit writes the marker and the
descriptor it wrote before, byte for byte. The runtime and the server's reader
of a table SHALL accept a descriptor of ten members whose eighth is `null` or
from `0` to 2^31-1, whose ninth is `null` or an action and whose tenth is a
whole number from `0` to 2^31-1, and the runtime a marker of the same shape,
and SHALL refuse the others, a descriptor or a marker of eleven members
among them. A test's cap shortens the wait ("A test's cap shortens the limit timers" of
`browser-runtime`) and `uitest.DeclaredTimeLimits()` lists the limit as kind
`upload` ("A test lists the declared time limits" of `test-helpers`): those
requirements state the rules. A form rendered in the browser SHALL write the
limit from its descriptor as the server does.

#### Scenario: The member in the marker and the descriptor
- **WHEN** direct forms are declared with `HookLimit` `2*time.Minute+1500*time.Microsecond`, with `ui.NoLimit` beside `ui.TimeLimit(time.Minute)`, with `time.Millisecond` beside `ui.Action("/upload")`, and with none
- **THEN** their markers end with `null,null,120001]`, `60000,null,0]` and `null,"/upload",1]`, their descriptors with the same three members, and the form with none keeps its marker `["formsDirect",0,"",["Cover","Files"]]` and its seven-member descriptor (`ui` `TestDirectHookLimitMember`; `internal/render` `TestFormDescriptorHookLimit`)

#### Scenario: Out of range
- **WHEN** a form is declared with a `HookLimit` of `-time.Second`, `999*time.Microsecond` or `2^31-1` ms plus 1 ms
- **THEN** the program panics while declaring, with `ui: form "x": ui.DirectUpload's HookLimit -1s is out of range: give from 1ms to 596h31m23.647s, or ui.NoLimit for no limit` for the first, and nothing is registered (`ui` `TestDirectHookLimitRefused`)

#### Scenario: The server reads a descriptor of ten members
- **WHEN** a table holds descriptors whose eighth to tenth members are `null,null,0`, `300,"/a",2147483647`, and `null,null,-1`, `null,null,2147483648`, `null,null,1.5`, `null,null,"5"`, `null,null,null`, `-1,null,5`, `null,"a",5`, `null,1,5`, `null,null,5,1`
- **THEN** the first two are accepted and every other is refused (`internal/render` `TestFormDescriptorHookLimit`, `TestFormDescriptorAction`)

#### Scenario: The browser reads descriptors and markers
- **WHEN** the browser reads descriptors and markers whose tenth member is `5`, `0`, `2^31-1`, and `-1`, `2^31`, `1.5`, `"5"`, `null`, or that have an eleventh member, and descriptors whose eighth or ninth is malformed
- **THEN** the first three are read, a table with any other descriptor is refused whole and any other marker is skipped, and a form's marker is its descriptor's entry with its lists written before the limit (`browser` `form.direct.test.mjs`: `a direct marker binds; a malformed one is skipped`; `limit.wire.test.mjs`: `a table comment's direct forms read their hook limit: none, declared`; `formRender.test.mjs`: `the marker grows only as far as the form needs`, `a descriptor's action is a same-origin path`)

#### Scenario: A declared limit is waited
- **WHEN** a form's marker ends with `null,null,120000` and its `begin`, `sign` or `complete` has no answer, and another form's marker ends with `0`
- **THEN** the first has one timer of 120000 ms and none of 30 seconds and its file fails at 120000 ms and not before; the second sets no timer and waits for its answer whatever time passes (`browser` `formDirect.limit.test.mjs`: `a begin waits the declared hook limit, not 30 s, then fails its file`, `a sign ...`, `a complete ...`, `a hook limit of 0 (ui.NoLimit) arms no timer: the hook waits for its answer`)

#### Scenario: A form rendered in the browser
- **WHEN** the browser renders a direct form from a descriptor whose tenth member is `120000`, and the form is submitted with a `begin` that never answers
- **THEN** its marker is `["post.rendered",0,"",["Cover"],[],[],[],null,null,120000]` and the file fails at 120000 ms (`browser` `formDirect.answers.test.mjs`: `a direct form rendered in the browser waits its declared hook limit and shows the table's words`)

### Requirement: The page carries the words of a file not uploaded
A page that places a direct form (`ref.FormRef`), or whose table carries the
form's descriptor, SHALL write in the member `u` of its signal table an entry
`[FORM, FIELD, TEXT]` for each stored file field of the form whose
`ui.ProblemText` wording of `ui.UploadFailed` for the page's request differs
from the English default, sorted by form, then field, each pair once, and
nothing otherwise: a page of an application that words nothing, or whose words
are the default, SHALL be byte for byte what it was. The runtime SHALL use the
entry's text as the starting field error of each file of that field, which the
answer of its `begin` replaces, and SHALL show it as text, never as HTML. It
SHALL be the error of a `begin` that got no answer and of a `begin` answered
400. The table's reader on both sides SHALL refuse a malformed member `u`
whole: one that is no array, an entry that is not an array of three strings,
a form or a field that is empty, a pair twice. The two readers check alike: the
server's (`uploadTextsOK`) requires a form that is not empty, a field that is
not empty and a pair once, and the runtime's (`parseUploads`) a form that is a
name (`isName`, a string that is not empty), a field that is a string that is
not empty and a pair once; the server writes only declared form names and
declared field paths, which pass both.

#### Scenario: The member
- **WHEN** a page places `formsDirect` with a function that words `UploadFailed` in Portuguese for the request, then without the function, then for a request it leaves alone
- **THEN** the table holds `"u":[["formsDirect","Cover","não pôde ser enviado"],["formsDirect","Files","não pôde ser enviado"]]` for the first, and the page of the other two is the same as a page that words nothing (`ui` `TestDirectPageCarriesUploadTexts`)

#### Scenario: The words of each form and field
- **WHEN** `ui.ProblemText` words `UploadFailed` for the forms `a` and `c`, the render placed `a` and `z`, noted a form `b` without direct uploads and carries `c` in a view's descriptors, and a form was noted while the table was paused
- **THEN** member `u` holds the entries of `a` and, where the browser renders the view, of `c`, sorted by form then field, none for `z` (default words), `b` or the paused form, and no member `u` at all for a render that has none (`internal/render` `TestUploadMember`; `ui` `TestFormUploadTexts`)

#### Scenario: The reader
- **WHEN** a table holds `"u":[["post","Cover","não pôde ser enviado"],["post","Files","falhou"]]`, and tables whose `u` is an object, an entry of two or four members, a number as the text, an empty field, an empty form, or the same pair twice
- **THEN** the first is read, the others refuse the table whole, on both sides (`browser` `signalTable.test.mjs`: `accepted tables are read whole`, `refused tables throw`, from `browser/testdata/signaltable.json`; `internal/render` `TestTableEntriesShared`)

### Requirement: The words of direct uploads follow the page shown
The runtime SHALL keep, for each form, the words that member `u` of the
latest table gave it. The table of a page SHALL replace the words of every form
once its page is shown, which is when the page starts (a document's start, and
the page region a navigation in place shows): those of a page with none
SHALL clear them, and a table taken for a navigation that is prepared and then
dropped SHALL change nothing. Another table (a shard's answer, a stay's) SHALL
set exactly its own words for each form it carries words or a descriptor for,
a descriptor with no words clearing them, and SHALL leave the words of the
other forms. A shard that places a direct form whose words are the default
carries neither words nor a descriptor for it: that form keeps the page's
words until the next page is shown.

#### Scenario: A page shown without words
- **WHEN** a page whose table holds words for `post.page` is started and then a page whose table holds none
- **THEN** the form's words are those of the first, then none, and a `begin` without an answer shows `could not be uploaded` (`browser` `formDirect.texts.test.mjs`: `a page shown without words clears every form's: a begin without an answer shows English`)

#### Scenario: A table taken and not shown
- **WHEN** the table of a page is read for a view navigation that is then dropped
- **THEN** the words a form had are kept (`browser` `formDirect.texts.test.mjs`: `a page's table taken and not shown (a view navigation prepared, then dropped) leaves the words`)

#### Scenario: A navigation in place
- **WHEN** the visitor navigates in place to a page without words, back to one with words, and (view navigation) to a page the browser renders
- **THEN** the form's words are cleared and set again as each destination is shown (`browser` `navigate.uploadWords.test.mjs`: `a navigation in place to a page without words clears them; back to one with words sets them`, `a view navigation to a page without words clears them`)

#### Scenario: A shard's or a stay's table
- **WHEN** a shard's answer words `post.shard` for `Cover`, a second one for `Files`, a third carries only the descriptor of `post.cleared`, and a fourth words and describes another form
- **THEN** `post.shard` has the words of the second alone, `post.cleared` has none and the form worded earlier keeps its words (`browser` `formDirect.texts.test.mjs`: `a shard answer's words for a form are exactly its words`, `a shard answer that describes a form and words none clears its words`, `a shard answer about another form leaves a form's words`)

### Requirement: A page words a direct form as that form
While a page words a direct form (the entries of member `u`), `ui.ProblemText`'s
function SHALL be called for `ui.UploadFailed` and each stored file field of
the form with the page's request, a copy whose method and context are the
page's, for which `ui.FormName` SHALL return the form's name, whatever the
request's query, and `cx.FormKey()` SHALL be `""`: a function words from the
request's language and viewer, never from posted values. `ui.FormName` SHALL
return what it did for every other request (requirement "A gate tells the form a
POST addresses" of `forms`). A panic of the function there SHALL be recovered
and logged and reported to `OnError` as the failure of that form, a `Failure` of
kind `form` with the form's name, the panic and its stack and the status `0`
(no answer carries these words): once for each stored file field worded, so
twice for a form of two fields, not once for the form. It SHALL write no entry
for that field, and the page SHALL render.

#### Scenario: The form worded
- **WHEN** a page places `formsDirect` and `formsDirectNoSign` and a function words `UploadFailed` with `ui.FormName(cx.Request())`, on a GET and on the 422 page of a post of `formsDirectNoSign`
- **THEN** member `u` holds `falhou em formsDirect` and `falhou em formsDirectNoSign` for each form's fields both times, and each form's `begin` answers its own `failed` text (`ui` `TestUploadTextsNameTheirForm`)

#### Scenario: Other requests keep their form
- **WHEN** `FormName` is asked about `POST /x?_form=formsDirect`, `POST /x?_form=formsDirect&_upload=begin` and `GET /x?_form=formsDirect`, and a post for `formsDirectNoSign` has the words of `formsDirect` worded
- **THEN** the answers are `formsDirect`, `formsDirect` and `""`, the function was told `formsDirect` twice, and the post's own `FormName` is still `formsDirectNoSign` (`ui` `TestFormNameOutsideTheWording`)

#### Scenario: A panic in the function
- **WHEN** the function panics while a page words `formsDirect`, whose input has two stored file fields
- **THEN** `OnError` was told failures of kind `form` and name `formsDirect` with status 0, one for each field, and the member holds no entry for it (`ui` `TestUploadTextsPanicIsTheWordedForms`, `TestFormUploadTexts`)

### Requirement: The hooks of another visitor's page
The `begin`, `sign` and `complete` hooks of another visitor's page SHALL be
refused as every act is (capability `sessions`, "An act of another visitor's
page is refused"), before their body is read. The `abort` hook SHALL run, and
its answer SHALL carry `X-Templstack-Session: changed`: it frees only an upload
a token the server sealed names, which the page that began it holds, and
refused it would stay in the store.

#### Scenario: The hooks that write
- **WHEN** `begin`, `sign` or `complete` is sent from another visitor's page, with a good body and with one that does not decode
- **THEN** each is answered the 412 of the refusal and no hook runs (`ui` `TestDirectHookVisitor`)

#### Scenario: Abort
- **WHEN** `abort` is sent from another visitor's page
- **THEN** it runs, is answered 204 and marked (`ui` `TestDirectHookVisitor`: `abort`)
