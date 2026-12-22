## MODIFIED Requirements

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

### Requirement: Declared file names
A begin request's file name SHALL be a base name without control
characters: one holding `/` or a control character SHALL be 400, and the
runtime SHALL show a begin 400 as the field error of a `begin` that got no answer:
the text the page's table carried for the field, and `could not be uploaded`
without one ("The page carries the words of a file not uploaded").

#### Scenario: A path in the name
- **WHEN** a begin request declares the name `a/b.png` or `a\n.png`
- **THEN** it is answered 400 and `Begin` does not run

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


## ADDED Requirements

### Requirement: An answered hook keeps its outcome
A hook of `begin`, `sign` or `complete` that is answered SHALL keep its
outcome, however long it took within its limit: a 400 SHALL be the field error
of its file as "Failed uploads" says; a 422 SHALL show the errors it carries
(the `sign`'s the field error of its file) and abort the uploads begun; a 412
SHALL fail the submission with `Failed()` `stale page`; any other status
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
