# Proposal

## Why

A branch was built without a change of its own. A form always posted to the
page it was shown on, so a form of the root layout (a dialog shown on every
page, the not-found page included) answered 404 on the error page of a path
that names no page, and posted to a different address from every page. An
application could not give such a form one address.

## What Changes

- `forms` ADDED "A form declares the address it posts to": `ui.Action(path)`
  among `ui.NewForm`'s options makes the form's `action` `path` plus `_form`
  (and `_key`) on every render, the server's page, a shard rendered again, an
  error page, a page's view in the browser and outside HTTP, the same bytes;
  without `cx.Stay` or a redirect the visitor goes to `path` without `_form`
  and `_key`, and without JavaScript the 303 and the 422 page are at `path`.
- `forms` ADDED "An action is checked when the form is created": `path` is a
  canonical local path, given once; every refusal panics at `ui.NewForm`,
  naming the form.
- `forms` ADDED "A form with an action is served at its address alone": a
  submission or an upload hook of the form at any other path answers as an
  unknown form name, before the form's function and with the same bytes; the
  form's package's middleware must still have run at `path`; the query of
  `path` is not compared; `path` is the page's address exactly as the tree
  spells it (another final slash answers 404, development logs it once per
  form); an action that names no page answers 404 and development warns.
- `forms` ADDED "The marker and the descriptor carry the action": the action
  is the ninth member of the marker and of the descriptor, after the time
  limit, which is `0` for the default only there; a form without the option
  writes neither, byte for byte.
- `forms` MODIFIED "Where a form posts", "A form declares its time limit" and
  "Descriptors of the forms of a page in its table": the exception of a form
  with an action, `0` as the eighth member before an action, and the ninth
  member.
- `browser-runtime` ADDED "The runtime posts a form to its action": the runtime
  posts in place, hooks included, to the action with `_form` and `_key`,
  shows the 422's errors in the form on screen, stays on `cx.Stay`; a marker
  whose action differs from its form's descriptor in the page's table is
  skipped as a malformed marker; a marker or descriptor holding an action of
  another origin is refused.
- `direct-uploads` MODIFIED "Hook requests are form requests": the hooks are
  served at the form's action.
- `test-helpers` MODIFIED "Submitting a form": `Submit` and the direct hooks
  post where the browser does, to the action, whatever the page.

## Impact

`ui/formaction.go` (`Action`, `actionOf`, `actionRefused`, `postedAt`,
`warnSlash`, `warnSlashRedirect`, `warnNoPage`), `ui/form.go`,
`ui/formserve.go` (`findForm`), `ui/slash.go`, `ui/route.go`,
`ui/testwire.go` (`formTarget`), `rx/ref/form.go`, `internal/render/form.go`
(`FixedFormAction`, `ValidFixedAction`), `internal/render/formdesc.go`
(`Marker`, `Wire`, `limitOK`, `actionOK`), `browser/formMarker.js`,
`browser/form.js` (`bindForm`), `browser/formRender.js`,
`browser/signalTable.js`, `docs/forms.md` ("One address on every page"). The
Chrome case `TestFormActionFromAnyPage` (`browser/e2e/formaction_e2e_test.go`)
was not run and no scenario cites it. Specification only: no code is changed
here.
