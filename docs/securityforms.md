# Security: cookies, sessions and forms

For an application author: the size limits of the calls that take a visitor's
value, what a form and an upload are checked for, and what stays your job.
The rest of the security page is `docs/security.md`.

## Cookies and sessions

The rules: `docs/sessions.md`, "Security" [`ui/cookie.go`, `ui/session.go`].

Four calls have a size limit, and a value from a visitor (a form field, a
query, a header) must be bounded before the call, as the application's own
check, not left to the call:

| Call | Limit | Beyond it |
|---|---|---|
| `ui.SetCookie` | name with its prefix and encoded value, 4000 bytes together | panic, a logged 500 |
| `ui.Flash` | kind 32 bytes, text 1024 bytes of UTF-8 | panic, a logged 500 |
| `cx.Emit` | detail 256 bytes, name 64, 8 events | the call fails with a logged 500 |
| `cx.Redirect` | destination 4096 bytes, `ui.LocalPath` checks it | 414, unlogged |

The encoded value of a cookie is longer than the text (`url.QueryEscape`).
`examples/language` and `examples/forms` refuse a note or a name that is too
long with `ui.Invalid` or an unchanged page; `examples/field_component` does the same
for a name, `examples/form_rows` bounds its rows and amounts [`ui/cookie.go`,
`ui/flash.go`, `ui/emit.go`, `ui/redirect.go`].

## Forms

`docs/forms.md` [`ui/form.go`, `ui/formserve.go`, `internal/render/formvalues.go`,
`internal/render/formfields.go`].

- Cross-site: a submission passes the cross-origin protection of procedures,
  a request the browser marks as cross-site is 403 whatever `ui.TrustOrigin`
  admitted, and one whose `Origin` differs from its `Host` is 403 unless
  admitted. A plain form cannot add a header and needs none: no token.
  These checks, and those of `_form`, `_key` and the content type, run before
  the page's middleware, and before the page function of a page mounted by
  hand outside a route tree (`TestHandMountedFormChecksFirst`).
- What that does not cover. A request without `Origin` and `Sec-Fetch-Site`
  passes, as for endpoints: a program other than a browser, but also an old
  browser that sends neither, or a proxy that strips them. Such a request
  from another site still carries the visitor's cookies when it is a
  top-level POST the visitor's browser makes without those headers, and a
  form that needs no cookie at all is not protected by cookies either: a
  sign-in form posted from another site signs the visitor in as the
  attacker (login CSRF), and the session cookie that answer sets is stored
  (`SameSite=Lax` limits when a cookie is sent, not when it is stored). An
  application that needs more puts a token of its own in the form: a random
  value in a hidden field, also kept in a cookie or the session, which the
  function compares before it does anything.
- Input: the URL-encoded body, or `multipart/form-data` for a form with a
  file field only (`docs/formuploads.md`), decoded strictly into the input type
  (`docs/formfields.md`, "Names and types");
  every name must be a field, a single field given once, UTF-8 throughout;
  1 MiB, 1000 fields, 256-byte names. A refusal is a plain 400 without the
  reason, which may hold what was sent. A value of a declared field that
  does not parse (a number, a bool other than `on`, `true` and `false`) is a
  field error: 422, the function does not run. An absent field is its zero
  value: an absent `bool` is `false`, which a forged request, or a select
  left on a disabled placeholder, sends by sending nothing. A field that
  decides something must not be a plain `bool` behind a select: make it a
  `*bool` and refuse nil (`docs/formfields.md`, "A choice that must be
  made").
- The destination after success without `cx.Redirect` is the page's own URL,
  which the visitor wrote: its query is escaped as a redirect rule escapes
  one. A URL over 4096 bytes, which no destination can hold, is a 414, and
  one that names another origin (a path that starts with two slashes or is an
  absolute `http` or `https` URL, a request line in absolute form without a
  path) a 400, both before the function runs, not logged.
- A URL-encoded body is never decoded from `r.PostForm`, where net/http drops a
  malformed pair. Your job: a wrapper before the page must not read the body,
  and a middleware that puts a reader of its own in the body's place reads that
  to the end or not at all. A body only partly read there is decoded from what
  is left, with no 400 and nothing logged for the fields that are missing; one a
  wrapper read to the end is a logged 400, but for a chunked one read without a
  parse, which counts as empty (`docs/forms.md`, "Where a form posts").
- The function runs for anyone who can load the page: it validates and checks
  that the visitor may do what it asks. A guard written in a layout
  (`ui.Redirect`, `ui.Fail`) does not cover it; the middleware of the form's
  package does: a form is attributed to that chain when it is created, as a
  procedure is, and a submission whose request did not run it is 404 before
  its body is read, whatever page it was posted to. The page is not
  checked: a gate that admits a public page by its path admits, at that
  path, every form its chain covers (`docs/middlewarecode.md`, "A page a
  gate lets through").
- Reflection: errors and values are written by templ's escaping on the
  server and as text in the browser. An `<input type="password">` never
  gets a value from `f.Field`, and its field is sensitive as if named with
  `ui.Sensitive` (`docs/formfields.md`): `f.Values` gives it zeroed after a
  failure, and nothing sent for it stays in the page: on the server's 422
  page and in place its control shows what its author wrote, or nothing (a
  hidden input in place; a control bound to a signal, whose signal is
  emptied too, a number field to its zero, a range to its `min`), after a 422 in place and after `cx.Stay(ui.KeepValues)`
  (`docs/formfields.md`). A template that itself writes such a control's
  `value` from a signal it fills in a handler shows what it writes. A row's password field is
  sensitive in every row, whatever control writes it; the form's
  descriptor and marker name it once, without its index (`Users.Pin`): a
  field's name, never a value. A password input written by hand in the form
  with a constant `name` is sensitive too, also when its `type` may be
  `password` among the constants generation follows it to
  (`docs/formfields.md`, "A password input written by hand"); name one of a
  computed name, or whose `type` comes from attributes passed in, with `ui.Sensitive`:
  without it, `f.Values` returns the password to your template, which must
  never write it back into the page.
- What a failure sends back (`docs/forms.md`, "What a refused form writes
  back"): the 422 answer to a submission in place holds the messages and,
  when the runtime asks (`X-Templstack-Values`), the texts sent and the
  input; the page of a failed document submission holds the same in its
  table where the browser may render the form's values again, and always
  while the browser renders views (development, or
  `ui.ServerNavigation(false)`). Always left out: sensitive fields, every
  control the page shows as a password input, however it is written, and
  file and stored file fields. The rest is the submitter's own input, in the
  answer to their own request, `no-store`, in no snapshot or history state
  (`docs/pageviews.md`, "What a view publishes"). A form with an input that
  may be a password's and whose name or type generation cannot read sends no
  values with the page: a closed block may hold that input, and nothing
  names it. The answer in place still holds the others: the visitor typed in
  a control the runtime saw as a password input, which it names in the
  request, and the answer leaves that field out. A hidden field and an
  unmarked token are among the rest.
- What a function gives to `ui.Again` is shown to the submitter and travels
  to their browser whole, also fields no control shows: put nothing there
  the visitor may not see.
- Double submit: the runtime ignores a submit while one of the form is under
  way. Without JavaScript two posts can arrive; a function that must not run
  twice keeps its own key.
- Every answer is `Cache-Control: no-store`; a 5xx drops the function's
  cookies, a 422 keeps them.
- Uploads: a file's name is the visitor's, never a path, at most 255 bytes (a
  longer one is a 400 before the function); its type; what a request keeps in
  memory and on disk: `docs/formuploads.md`, "Uploads and security".
- Direct uploads (`ui.Direct`, `docs/directuploads.md`): the runtime makes
  its first cross-origin requests, PUTs of the files' parts, only to URLs a
  same-origin hook answered; the server refuses a URL that is not https
  (http for a loopback host or a plain HTTP page: development mode, or a
  request without TLS through `ui.PlainHTTP`, as for cookies), carries user
  information or a fragment, and the runtime an answer reached by a
  redirect. The hooks need `X-Templstack-Request: 1` and JSON, as a
  procedure, behind the form's checks and the page's middleware; 1 MiB per
  request. The application's reference is sealed (HMAC under a key derived
  from `ui.Secret`, bound to the form, its instance, the field and the kind
  of token, 24 hours), so the function receives only references a
  `Complete` accepted. A stored token is a bearer value for 24 hours:
  whoever holds it can submit it to this form, repeatedly. Record the
  visitor at `Begin`; in the function accept only their references, each
  attached once. Put a form with `Direct` behind authentication or a rate
  limit: anyone who can load the page can create uploads at the store. What
  else stays yours (the real size, name and type, the bucket's CORS):
  `docs/directuploads.md`, "What the application does itself".
