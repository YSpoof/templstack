# Forms

A sign-up form that works without JavaScript and is submitted in place with
it: typed input (a number, a checkbox, a nested field, a password), errors
next to the fields and one of the form's own, the typed values kept after a
failure but for the password, which is never given back, and a welcome
flash after the redirect. Most controls are written with `signUp.Field`,
which also marks a field in error for screen readers; City shows the
explicit style. Below it, a shopping list whose dialog
stays open for the next entry: the list is rendered again, a flash shows in
a toast, an error goes away as you type, and the dialog opens without the
errors of its last use. At the bottom, a shelf whose rows each hold their own
instance of one form, `renameRow.At(row.ID)`: a row is busy, and fails, on
its own. A second page, `/join`, is the smallest form: every control written
with `join.Field`.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/forms
```

Try: press `Sign up` with the fields empty: the errors show next to the
fields and focus moves to the first one, which a screen reader announces
with its error (`aria-invalid`, `aria-describedby`). Type a password that is
too short: it is gone after the failure, while the other fields keep what
you typed. Leave the newsletter on `Choose…`: `choose yes or no`, and the select shows `Choose…` again (a `*bool`). Type `abc` as the age: `is not a
whole number`. Sign up as `ada`: the name is taken. Sign up as anyone else:
the page shows `Welcome, ...!` once; reload and it is gone. Press `Add
items`, then `Add` with the field empty: the error goes away as you type.
Add `Tea`: the dialog stays open with the field empty, the list shows `Tea`
and the toast `Added Tea.`. Add `Tea` again, close the dialog and open it:
the error is gone, the text you typed is still there. On the shelf, empty a
row's title and press `Rename`: only that row shows the error; rename two rows
quickly one after the other: both are sent. Then turn JavaScript off
in the browser and do the same: the browser posts the form, and the page
comes back with status 422, the errors and what you typed. Post it by hand:

```sh
curl -i -X POST -H 'Content-Type: application/x-www-form-urlencoded' \
  -d 'Name=linus&Age=42&Address.City=Lisbon&Password=correct+horse&Terms=true' 'http://127.0.0.1:8080/?_form=forms.signUp'
```

To run several instances behind a load balancer, give each the same secret,
so the flash of a redirect reaches the instance the destination lands on:
`FORMS_SECRET=$(openssl rand -base64 32)`, exported once and shared;
`main.go` passes it to `ui.Secret` (`docs/sessions.md`, "Several instances").

- `signup.go`: the input type and the form, `ui.NewForm` with
  `ui.Sensitive("Password")`; its function returns `ui.Invalid` errors,
  joined, or sets a flash with `ui.Flash` and redirects with `cx.Redirect`.
- `items.go`: the dialog's form, which stays with `cx.Stay()`, refreshes the
  list's shard with `cx.Refresh`, emits `app:added` and sets a flash. It
  declares the list with `ui.Refreshes`, so the stay answer carries the
  list's new content: one request (`docs/singleflight.md`).
- `ui.DescribedBy("passwordHint")` in `app.templ`: the password's hint stays
  named in `aria-describedby`, the error's id joining it while one shows.
- `ui.ProblemText` in `main.go`: `is not a whole number` is worded in
  Portuguese for an `Accept-Language` that starts with `pt` (try `abc` as the
  age with `curl -H 'Accept-Language: pt-BR'`); `failedText` in `app.templ`
  maps the codes of `Failed()` to sentences.
- `join.go`, `join.templ`: the page `/join` and its form, whose success
  redirects to `/` with a flash.
- `shelf.go`: the rows, read by the `forms.shelved` resource, and `renameRow`, whose function reads the row's key
  with `cx.FormKey()` and checks it, since the visitor sends it.
- `app.templ`: `Layout`, the document, which shows the flash of a redirect with
  `ui.Flashed(ctx)` (a layout may read the request; a page the browser
  renders may not); `{ signUp.Attrs()... }` on the `<form>`, `{ signUp.Field(...)... }`
  on most controls and `{ signUp.ErrorFor(...)... }` on their error
  elements, `signUp.Error(...)` next to each field, `signUp.Values(...)` for
  City's value after a failure,
  `signUp.Pending()` and `signUp.Failed()` for a submission in place,
  the toast, a signal that
  `on.Flash` fills with the flash of an answer in place (no script of the
  page's own), and the button whose handler calls `addItem.Reset()` before
  it opens the dialog; on the shelf, `{{ rf := renameRow.At(row.ID) }}` in
  the loop over `shelved.Get(ctx)`, and `rf.Attrs()`, `rf.Values`, `rf.Pending()` and
  `rf.Error` as for any form.
- `forms_test.go`: both kinds of submission on the wire, the flash's cookie
  and header, and what the framework refuses before the function runs;
  `forms_e2e_test.go` drives the page in headless Chrome
  (`scripts/e2e.sh -run TestFormsInTheBrowser`).
- `join_e2e_test.go`: `/join` rendered by the browser from its view, its
  form included: errors in place, then the redirect with its flash;
  `newsletter_e2e_test.go`: the choice that must be made, failed in place
  and as a document, and gone after a navigation away and back. Their
  drivers, and those of `forms_e2e_test.go`, are in `testdata/`.

Read `docs/forms.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/forms`.
