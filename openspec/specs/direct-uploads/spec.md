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
runtime SHALL show a begin 400 as the field error `could not be uploaded`.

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
A part that failed for good, a collected header the answer lacks, or a 400
of sign or complete SHALL abort the uploads begun and not completed, show
the field error `could not be uploaded`, leave `Failed()` empty and send no
submission. A missing collected header SHALL also log a console error that
names it and the storage's CORS setting that exposes it. A hook that had no
answer read whole within its time limit is not one of these: it fails the
submission with `Failed()` `timeout` ("Hook requests have a time limit").

#### Scenario: Part fails for good
- **WHEN** a PUT is answered 500 four times
- **THEN** the field shows `could not be uploaded` and one abort request is sent

#### Scenario: Header not exposed
- **WHEN** a PUT answers 200 without the collected `ETag`, which the storage's CORS does not expose
- **THEN** the field shows `could not be uploaded` and the console names `ETag` and the CORS fix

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
SHALL show its own constant `could not be uploaded` (`uploadFailed`) when the
answer holds none, and for begin's own 400, a request no browser sends for a
real file. begin's 422 for a file name the server does not take SHALL word
`ui.UploadFailed` the same way, and begin's 422 for a file of too many parts
SHALL word `ui.UploadTooLarge`, and the browser SHALL show each at the field. A
panic in the function SHALL leave the default text, the answer and the abort of
the upload as they are without a function, and SHALL be reported to `OnError`
as a `Failure` of kind `form` with the form's name and the status of the answer
(200 for begin's answer, 422 for its 422).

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
- **WHEN** begin answers no `failed` and a part fails for good, or begin answers 400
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
limit of 30 seconds, from its send until its answer is read whole, whatever
`ui.TimeLimit` the form declares. Past it the request SHALL be aborted, the
uploads begun and not completed SHALL be aborted at the server through the
abort hook (none after a `begin`: nothing was begun), no submission SHALL be
sent, `Failed()` SHALL read `timeout`, `Pending()` SHALL end, and
`templstack:error` SHALL be dispatched with kind `form`, the form's name,
status 0 and reason `timeout`. A hook past its limit SHALL NOT be sent again.
A `sign` the runtime asked ahead, for a part that is not yet to be put, SHALL
keep its failure until the part that needs it: the other parts go on, and then
the submission fails `timeout`, the hook not sent again. An answer within the limit
SHALL win and clear its timer. A release of the page SHALL end a waiting hook
silently, with its timer cleared; the abort hook SHALL have no limit and no
signal, so that it outlives the page. The parts of a file SHALL keep their 60
seconds without upload progress ("Retries of a part").

#### Scenario: A hook without an answer
- **WHEN** a `begin`, a `sign` or a `complete` request has no answer
- **THEN** nothing happens at 29.999 seconds; at 30 seconds `Pending()` is false, `Failed()` is `timeout`, one `templstack:error` of kind `form` with status 0 and reason `timeout` is dispatched, no timer is left, the hook was sent once, and the uploads begun are aborted (no abort after a `begin`) (`browser` `formDirect.limit.test.mjs`: `a begin without an answer fails the uploads with timeout at 30 s`, `a sign ...`, `a complete ...`)

#### Scenario: A hook answered in time
- **WHEN** the `begin` is answered 100 ms before its limit
- **THEN** `sign` and `complete` follow, no timer is left, and nothing fails when the limit passes (`browser` `formDirect.limit.test.mjs`: `a hook answered just before its limit goes on and leaves no timer`)

#### Scenario: A release while a hook waits
- **WHEN** the page is released while the `complete` request waits
- **THEN** the timer is cleared, an abort request is sent, with no signal, and nothing is reported when the limit passes (`browser` `formDirect.limit.test.mjs`: `a release while a hook waits is silent, also after its limit's moment; the abort hook has no limit`)

#### Scenario: A sign ahead
- **WHEN** a file of five parts is uploaded, the `sign` for the fifth is asked ahead while the first four upload, and it has no answer
- **THEN** at 30 seconds the submission is still under way and `Failed()` is empty; once the first four parts are put the submission fails `timeout`, one abort is sent and `sign` was sent once (`browser` `formDirect.limit.test.mjs`: `a read-ahead sign past its limit is not sent again: the part that needs it fails the uploads with timeout`)

#### Scenario: A sign in the middle of a file
- **WHEN** a `sign` that a part needs has no answer
- **THEN** at 30 seconds the submission fails `timeout`, and the hooks sent are `begin`, `sign`, `abort` (`browser` `formDirect.limit.test.mjs`: `a sign past its limit in the middle of a file fails the uploads with timeout, sent once`)

#### Scenario: No timer outlives a hook
- **WHEN** a hook's fetch ignores the abort of a released page, or 50 submissions with direct uploads are made
- **THEN** no timer is left after the release, and no abort listener is left on the page (`browser` `formDirect.limit.test.mjs`: `no timer outlives its page, also when a hook's fetch ignores the abort`, `no abort listener is left after 50 submissions with direct uploads`)
