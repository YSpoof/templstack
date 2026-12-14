# Spec Delta

## MODIFIED Requirements

### Requirement: Fields map to the input struct
A field's name in the body SHALL be the exported Go field name; a field of a
nested struct SHALL be named `Outer.Inner`. A slice of `string`, `int` or
`float64` SHALL take every value of its name in order. Field types SHALL be
`string`, `int`, `float64`, `bool`, named types of those, such slices, the
file fields of `form-uploads`, and nested structs of these, at most 8 levels
deep.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]`

### Requirement: Limits of a submission
A URL-encoded body SHALL be at most 1 MiB and hold at most 1000 name-value
pairs, both answered 413 beyond; a name SHALL be at most 256 bytes, answered
400 beyond. A multipart body has the limits of `form-uploads`. The runtime
SHALL check the same limits, from the shared table, before it sends, and
SHALL then send nothing and set `Failed()`.

#### Scenario: Too many fields
- **WHEN** a body holds 1001 pairs
- **THEN** the answer is 413 and the function does not run

#### Scenario: Checked in the browser
- **WHEN** an enhanced form would send 1001 pairs
- **THEN** no request is sent and `Failed()` is not empty

### Requirement: Requests are checked
After the cross-origin check, a submission SHALL be checked in this order
before the function runs: `_form` names a form (404 otherwise); the content
type is the form's (415 otherwise): `multipart/form-data` with a boundary for
a form with a file field, else `application/x-www-form-urlencoded` with no
charset or `utf-8`; these run before the page's middleware. Then the page
function names a page (404 otherwise); then the limits and the decoding.

#### Scenario: Unknown form
- **WHEN** `POST /signup?_form=nothing` arrives
- **THEN** the answer is 404

#### Scenario: Multipart
- **WHEN** a submission to a form without a file field has `Content-Type: multipart/form-data`
- **THEN** the answer is 415 and the function does not run

#### Scenario: URL-encoded to an upload form
- **WHEN** a submission to a form with a file field has `Content-Type: application/x-www-form-urlencoded`
- **THEN** the answer is 415 and the function does not run

#### Scenario: Path that names no page
- **WHEN** `POST /posts/abc?_form=edit` arrives and `/posts/{id}` takes an `int`
- **THEN** the answer is 404 and the function does not run

### Requirement: Enhanced submission
On a form with the marker, the runtime SHALL take the submit event after the
element's own handlers and send the fields of `FormData(form, submitter)`,
URL-encoded for a form without a file field and as `multipart/form-data` for
one with (`form-uploads`), with `X-Templstack-Request: 1`, to the page's own
origin, never using an answer that an HTTP redirect led to. It SHALL forget
fetched pages as a procedure call does.

#### Scenario: Same text as without JavaScript
- **WHEN** in a form without a file field a textarea holds a line break, or a file input a file `report.pdf`
- **THEN** the body holds the line break as CRLF and the file as `report.pdf`, as the browser's own submission does (`forms.json`, `entries`)

#### Scenario: Submitter value
- **WHEN** the visitor submits with `<button name="Plan" value="pro">`
- **THEN** the body holds `Plan=pro`

### Requirement: Failed enhanced submission
Any other answer, a malformed 422 body, or a network error SHALL set
`Failed()` as for procedures (`status N`, `network`, `malformed response`,
`stale page` for a page of another build the visitor kept)
and keep the errors shown; a redirect destination the navigation refuses
SHALL set `redirect refused`, and a submission over the limits `too large`.
A submission stopped by `f.Cancel()` or by the release of its page
(`form-uploads`) SHALL NOT set `Failed()`.

#### Scenario: Server failure
- **WHEN** the answer is 500
- **THEN** `Failed()` is `status 500` and the errors shown before stay

#### Scenario: Stopped by the visitor
- **WHEN** a handler calls `f.Cancel()` while the request is under way
- **THEN** `Failed()` stays empty and the errors shown before stay
