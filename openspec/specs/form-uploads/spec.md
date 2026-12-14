# form-uploads Specification

## Purpose

File uploads let a form take files through ordinary file inputs, with or
without JavaScript, and let a page show the progress of an upload in place
and stop it.

## Requirements

### Requirement: File fields
A field of a form's input struct SHALL be allowed to be a
`*multipart.FileHeader`, taking one file, or a `[]*multipart.FileHeader`,
taking every file of its name in order, at the top level or in a nested
struct. A one-file field SHALL be `nil` and a slice empty when no file was
sent; an empty part without a file name, as a browser sends for an empty file
input, SHALL count as no file.

#### Scenario: One file
- **WHEN** a form with `Avatar *multipart.FileHeader` is submitted with a file `me.png` of 3 bytes in the input named `Avatar`
- **THEN** the function receives `Avatar` with `Filename` `me.png` and `Size` 3, and `Open()` gives the 3 bytes

#### Scenario: No file chosen
- **WHEN** the same form is submitted with the file input left empty, which the browser sends as a part named `Avatar` with an empty file name and no content
- **THEN** `Avatar` is `nil` and the function runs

#### Scenario: Empty input for several files
- **WHEN** a form with `Photos []*multipart.FileHeader` is submitted with its `multiple` input left empty
- **THEN** `Photos` is empty and the function runs

#### Scenario: Several files
- **WHEN** a form with `Photos []*multipart.FileHeader` is submitted with two files in an input named `Photos` with `multiple`
- **THEN** `Photos` holds both, in the order sent

#### Scenario: File name with a path
- **WHEN** a file part names its file `../../etc/passwd`
- **THEN** the `Filename` the function sees is `passwd`

### Requirement: A form with a file field is a multipart form
For a form whose input has a file field, `f.Attrs()` SHALL also write
`enctype="multipart/form-data"`, and for any other form it SHALL write no
`enctype`. Which content type a form takes SHALL depend on its input type
alone.

#### Scenario: Attributes of an upload form
- **WHEN** a page renders `<form { upload.Attrs()... }>` for a form with a file field
- **THEN** the form has `method="post"`, its action, its marker and `enctype="multipart/form-data"`

#### Scenario: Form without a file field
- **WHEN** a page renders the `Attrs` of a form whose input has no file field
- **THEN** the form has no `enctype`

### Requirement: Decoding of a multipart submission
A part with a file name SHALL be a file and any other part a text value,
decoded by the rules of the other forms. A file for a field that is not a
file field, a text value that is not empty for a file field, a second file
for a one-file field, a name that is no field path, or a malformed multipart
body SHALL be answered 400 before the function runs.

#### Scenario: Text next to a file
- **WHEN** the body holds a text part `Title` `Holiday`, a text part `Year` `2026` and a file part `Photo`
- **THEN** the function receives `Title` `Holiday`, `Year` 2026 and the file

#### Scenario: File where text belongs
- **WHEN** the body holds a file part named `Title` and `Title` is a `string`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Text where a file belongs
- **WHEN** the body holds a text part named `Photo` with the value `x` and `Photo` is a file field
- **THEN** the answer is 400 and the function does not run

#### Scenario: Two files for one
- **WHEN** the body holds two file parts named `Avatar` and `Avatar` takes one file
- **THEN** the answer is 400 and the function does not run

#### Scenario: Number that does not parse
- **WHEN** the body holds a text part `Year` `abc` next to a file
- **THEN** the function does not run and the answer is a failure with the field error `is not a whole number` for `Year`

### Requirement: Upload limit of a form
The body of a multipart submission SHALL be at most 8 MiB, or the number of
bytes the form was created with (`ui.UploadLimit(bytes)` as an option of
`ui.NewForm`), and SHALL be answered 413 beyond, the function not run. An
`UploadLimit` that is not positive, given twice, or given to a form without a
file field SHALL panic when the program starts, with a message that names the
form.

#### Scenario: Default limit
- **WHEN** a form with a file field and no option receives a body of 9 MiB
- **THEN** the answer is 413 and the function does not run

#### Scenario: Raised limit
- **WHEN** a form created with `ui.UploadLimit(64 << 20)` receives a body of 9 MiB
- **THEN** the function runs

#### Scenario: Limit on a text form
- **WHEN** `ui.NewForm("signup", fn, ui.UploadLimit(1 << 20))` is called and the input has no file field
- **THEN** the program panics at start and the message names `signup`

### Requirement: Limits of the parts
A multipart submission SHALL hold at most 1000 parts and text values of at
most 1 MiB together, both answered 413 beyond; a part's name SHALL be at most
256 bytes, and a file's name, counted in bytes after the standard library
keeps its last path element, at most 255 bytes, each answered 400 beyond,
before the function runs. An empty file name stays no file.

#### Scenario: Too many parts
- **WHEN** a multipart body holds 1001 parts
- **THEN** the answer is 413 and the function does not run

#### Scenario: Too much text
- **WHEN** the text values of a multipart body are 2 MiB together and the form's limit is 8 MiB
- **THEN** the answer is 413 and the function does not run

#### Scenario: File name too long
- **WHEN** a file part's name is 256 bytes, such as 128 times `é`
- **THEN** the answer is 400, the function does not run and the files of the submission are removed; a name of 255 bytes is decoded

### Requirement: Lifetime of an uploaded file
An uploaded file SHALL be readable through `Open()` for as long as the form
function runs. Whatever the server stored for a submission SHALL be removed
when its answer is written, whether the function returned `nil`, errors or
panicked, and when the submission was refused before the function ran.

#### Scenario: Stored copy removed
- **WHEN** a submission with a 4 MiB file was answered, with a success or a failure
- **THEN** no file of that submission is left in the temporary directory

#### Scenario: Refused after the body was read
- **WHEN** a 4 MiB file arrives with a text value for a file field
- **THEN** the answer is 400 and no file of that submission is left in the temporary directory

### Requirement: Errors and values of a file field
A file field SHALL take errors as any field does: `ui.Invalid(field, message)`
names it and `f.Error(field)` reads it, checked at generation as for other
fields. `f.Values(initial)` after a failed submission SHALL give `nil` for a
one-file field and an empty slice for a slice of files.

#### Scenario: Error on a file field
- **WHEN** the function returns `ui.Invalid("Avatar", "larger than 2 MB")`
- **THEN** the answer is a failure and `f.Error("Avatar")` is `larger than 2 MB`

#### Scenario: Values after a failure
- **WHEN** a page renders again for a failed document submission that held a file and a `Title`
- **THEN** `f.Values(init).Title` is the title sent and `f.Values(init).Avatar` is `nil`

#### Scenario: Misspelled file field
- **WHEN** a template writes `upload.Error("Avatr")` and the input has `Avatar`
- **THEN** generation fails with a message that the input has no field `Avatr`

### Requirement: Multipart submission without JavaScript
A document submission of a multipart form SHALL be answered as that of any
form: 303 on success, the page again with 422 on a failure, with the errors
and the text values sent.

#### Scenario: Upload without JavaScript
- **WHEN** a browser with JavaScript off submits a multipart form with a file and the function returns `nil`
- **THEN** the answer is 303 to the destination

#### Scenario: Failure without JavaScript
- **WHEN** the function returns a field error for a document submission
- **THEN** the page is rendered again with 422, the error next to its field and the text values in place

### Requirement: Multipart submission in place
The runtime SHALL send a multipart form's submission as
`multipart/form-data` built from `FormData(form, submitter)`, files included,
with `X-Templstack-Request: 1` and the page's build, and SHALL treat its
answers as those of any form. An answer that an HTTP redirect led to SHALL be
a failed submission (`network`).

#### Scenario: Upload in place
- **WHEN** the visitor submits a multipart form holding a 5 MiB file and the function returns `nil`
- **THEN** the function receives the 5 MiB, and the destination is shown in place

#### Scenario: Errors in place
- **WHEN** the answer is 422 with an error for `Avatar`
- **THEN** the text bound to `upload.Error("Avatar")` shows it, the file input keeps its file, and focus moves to the `Avatar` input

#### Scenario: File replaced by a script
- **WHEN** a script replaces the files of the input through a `DataTransfer` (a photo converted to JPEG) before the visitor submits
- **THEN** the body holds the files the input has at the moment of the submit

#### Scenario: Redirected answer
- **WHEN** the answer to a multipart submission came from another URL than the one it was sent to
- **THEN** `Failed()` is `network` and the answer is not used

#### Scenario: Old page during an upload
- **WHEN** a page of build `b1` submits a 16 MiB upload and the server's build is `b2`
- **THEN** the function does not run and the runtime reloads the page

### Requirement: Uploads checked before they are sent
The runtime SHALL know the form's upload limit from the page and, when the
files of a submission are together larger than it, SHALL send nothing and set
`Failed()` to `too large`. It SHALL apply the limits of the parts (their
count, the text values together, a name's length) in the same way.

#### Scenario: File over the limit
- **WHEN** the visitor submits a 9 MiB file to a form whose limit is 8 MiB
- **THEN** no request is sent and `Failed()` is `too large`

#### Scenario: Too much text
- **WHEN** the visitor submits a multipart form whose text values are 2 MiB together
- **THEN** no request is sent and `Failed()` is `too large`

#### Scenario: Raised limit known to the page
- **WHEN** the form was created with `ui.UploadLimit(64 << 20)` and the visitor submits a 9 MiB file
- **THEN** the request is sent

### Requirement: Upload progress
`f.Sent()` and `f.Total()` SHALL give the bytes of the request body sent so
far and in all for the multipart submission under way, and `f.Progress()`
their ratio, from 0 to 1, 0 while the total is unknown. They SHALL be 0 when
a submission starts, SHALL stay at their last values until `Pending()`
becomes false, and SHALL then be 0. They SHALL be 0 for a form without a
file field and on the server, and SHALL be held per page and form name as the
form's other state.

#### Scenario: Bar that follows an upload
- **WHEN** a page shows `<progress value={ upload.Progress() }>` and the visitor submits a file over a slow connection
- **THEN** the bar moves from 0 to 1 in several steps while `Pending()` is true

#### Scenario: Bytes
- **WHEN** half of a 4 MiB body was sent
- **THEN** `Sent()` is about 2 MiB, `Total()` is the size of the body, a little above 4 MiB, and `Progress()` is about 0.5

#### Scenario: After the answer
- **WHEN** a submission ended with a 422
- **THEN** `Pending()` is false and `Progress()`, `Sent()` and `Total()` are 0

#### Scenario: Form without a file field
- **WHEN** a form without a file field is submitted in place
- **THEN** `Progress()`, `Sent()` and `Total()` stay 0

#### Scenario: On the server
- **WHEN** a page is rendered on the server
- **THEN** `Progress()`, `Sent()` and `Total()` are 0

### Requirement: Cancelling a submission
`f.Cancel()` in a handler SHALL stop the request of the submission of `f`
under way, of a multipart form or any other: `Pending()` SHALL become false,
`Failed()` SHALL be empty and the errors shown SHALL stay. It SHALL do
nothing when no request is under way, the answer having arrived included.
Releasing the page SHALL stop the request too. On the server `Cancel` SHALL
do nothing.

#### Scenario: Cancel during an upload
- **WHEN** the visitor clicks a button whose handler calls `upload.Cancel()` while the body is being sent
- **THEN** the request is aborted, the form function does not run, `Pending()` is false, `Failed()` is empty and `Progress()` is 0

#### Scenario: Submit again after a cancel
- **WHEN** the visitor submits the form again after a cancel
- **THEN** a new request is sent

#### Scenario: Nothing under way
- **WHEN** a handler calls `upload.Cancel()` and no submission is under way
- **THEN** nothing changes

#### Scenario: Page left during an upload
- **WHEN** the visitor goes to another page in place while an upload is under way
- **THEN** the request is aborted

#### Scenario: Page released after the answer
- **WHEN** the answer of a submission was read, the function having emitted `app:saved`, and the page is released while its destination loads
- **THEN** the destination is shown and `app:saved` is dispatched, as for a submission that was not released

#### Scenario: Cancel while the destination loads
- **WHEN** a handler calls `upload.Cancel()` after the answer arrived and while `Pending()` is still true
- **THEN** nothing changes and the destination is shown

### Requirement: Multipart answers in the shared table
The upload limit, and the cases of a multipart submission with the server's
answer and the runtime's reaction, SHALL be listed in
`browser/testdata/forms.json`, read by the Go tests and the browser tests
alike.

#### Scenario: Both sides read the limit
- **WHEN** the table names the default upload limit
- **THEN** a Go test checks the server's default against it and a node test the runtime's
