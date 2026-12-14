# Design

## Context

Pages answer `GET` and `HEAD` only; `servePage` renders the whole page into
memory before it writes, so a render can still choose its status. Procedures
(`POST /_templstack/call/NAME`) need the runtime: `X-Templstack-Request: 1` and
a JSON body, which a plain form cannot send. `on.Submit` binds a handler but a
handler cannot prevent the default. The strict decoder of
`internal/render/values.go` reads JSON, not form bodies. `routeProtect`
(`ui/route.go`) already guards protected endpoints with
`http.CrossOriginProtection`, which needs no token and no custom header.
`add-redirects` brings `cx.Redirect`, the destination rule, the 204 answer with
`X-Templstack-Redirect` and the runtime's `go(dest)`. `add-middleware` wraps
each page route in its directory's chain (`Behind`) and turns a middleware
3xx into the 204 answer for the runtime's fetches.

Status: approved. The project owner approved the recommended answer to each
question below, which are decided; the specs are written on them. Built after
`add-redirects`, `add-middleware`, `add-status-flow` and `add-sessions`; the
notes "As built" record where the code taught otherwise.

## Goals / Non-Goals

**Goals:** a form that works with no JavaScript; the same form enhanced in
place; typed input; errors next to fields on the server render and reactively
in the browser; no session needed; cross-site posts refused; bounded input.

**Non-Goals:** files, multipart, slices of structs, a client-side validation
language, flash messages, deduplicating submissions on the server.

## Decisions

### 1. API: one constructor, one error helper, five methods

```go
type Signup struct {
	Email   string
	Age     int
	Terms   bool
	Tags    []string
	Address struct{ City string }
}

var signup = ui.NewForm("signup", func(cx *ui.Cx, in Signup) error {
	if taken(in.Email) {
		return ui.Invalid("Email", "is taken")
	}
	save(in)
	cx.Redirect("/welcome")
	return nil
})
```

```templ
{{ v := signup.Values(Signup{}) }}
<form { signup.Attrs()... }>
	<p role="alert">{ signup.Error("") }</p>
	<input name="Email" type="email" value={ v.Email } required/>
	<span>{ signup.Error("Email") }</span>
	<input name="Terms" type="checkbox" checked?={ v.Terms }/>
	<button disabled?={ signup.Pending() }>Sign up</button>
	<span>{ signup.Failed() }</span>
</form>
```

- `ui.NewForm[T](name string, fn func(cx *ui.Cx, in T) error) Form[T]`:
  package-level, unique name (procedure name rule, own namespace), panics at
  start on a bad name, a nil function, a second form of the name, or a `T`
  outside the field rule (decision 2). Reason: same shape as `NewProc1`.
- `ui.Invalid(field, message string) error`: field `""` is the form-level
  error. Several are joined with `errors.Join`. Reason: plain Go errors, no
  result type to learn.
- `f.Attrs()`: the `<form>` attributes. `f.Error(field) string`,
  `f.Pending() bool`, `f.Failed() string`: reactive reads.
  `f.Values(initial T) T`: the submitted input on a failed render, else
  `initial`; server only.

`Attrs` is rewritten by `templstack generate` into
`ref.FormRef(ctx, f)` (as `Bind`), which needs `ctx` for the token and the
request. Go code outside a template calls `ref.FormRef` itself.

As built: `Error` and `Values` need the render's context too (the outcome of
the submission lives there), and a template's Go expression does not pass
it, so the generator rewrites them as well, wherever they stand, inside the
arguments of a marker included: `ref.FormError(ctx, f, field)` and
`ref.FormValues(ctx, f, initial)` (`internal/templgen/forms.go`; the
rewriter's copy of Go text applies them). The methods themselves panic with
a message naming the ref form. `ref` cannot import `ui` (the internal tests
of `ui` import `ref`), so it reaches a form through `render.FormOf`, as the
payload reaches procedures.

### 2. Field mapping

- A field's name is its exported Go field name; a nested struct field is
  `Outer.Inner` (depth at most 8). No tags: the wire format refuses tagged
  fields too, and one naming rule is enough.
- Field types: `string`, `int`, `float64`, `bool`, named types of those,
  slices of `string`, `int`, `float64` (a repeated name), and nested structs
  of these. Refused at start: tags, unexported or embedded fields, slices of
  structs or bools, other kinds. Reason: indexed names (`Items.0.Name`) need
  their own rule; deferred.

### 3. Decoding

Only the body, never the query (the query belongs to the page). Rules, in
`internal/render/formvalues.go`, table-tested:

| Input | Result |
| --- | --- |
| field absent | zero value (empty slice for a slice) |
| `string` | the text as sent, valid UTF-8 |
| `int` | empty → 0; else ASCII spaces trimmed, `-?[0-9]+` within 64 bits, leading zeros allowed |
| `float64` | empty → 0; else spaces trimmed, an HTML valid floating-point number, finite |
| `bool` | absent → false; `on` or `true` → true; `false` → false |
| slice | every value of the name, in order, each by its element rule |

A number that does not parse is a **field error** ("is not a whole number",
"is not a number"): the visitor typed it, so it goes back as a 422 and the
handler does not run. Everything that only a crafted request makes is
**400** before the handler: a name that is no field path, a scalar name
given twice, a bool value outside the three, invalid UTF-8, a malformed body.
The canonical number form of the wire format is not used: browsers send
`042` from a number input.

### 4. Limits

Body at most 1 MiB (`maxBody`, 413), at most 1000 name-value pairs (413), a
name at most 256 bytes (400). Pinned in `browser/testdata/forms.json`; the
runtime checks them before sending, as it does for shards.

### 5. Where the form posts: the page's own URL

`Attrs` writes `method="post"` and `action` = the page request's path and
query with `_form=NAME` set (an existing `_form` replaced). Page URLs answer
`POST` when `_form` names a registered form; without `_form` a `POST` keeps
its 405. Reasons: a failed submission renders that page in the same request
with no state carried anywhere; the address bar keeps the page's URL, so
relative links and a reload work; a form in a layout posts to whatever page
it is on; path parameters reach the handler through `cx.Request()`; the
page's middleware (`add-middleware`) covers its submissions.

Order on `POST`: dev-host check, cross-origin protection (as
`routeProtect`: cross-site 403, `Origin` against `Host`, `TrustOrigin`),
`_form` lookup (404 unknown), content type (415), body and limits
(413/400), the page function is called (a path that names no page: 404, the
handler does not run), decoding (400 or field errors), then the handler.

As built: the generated handler registers each page with `templstackPage(mux,
path, h)`, which registers `GET path` with `h` and `POST path` with
`gen.FormPost(h)`; `h` holds the page's chain. `FormPost` answers 405
without `_form`, then the dev-host check, 403 (cross-site, then
`crossOrigin.Check`), 404 for an unknown form, 415, all before the chain;
then `servePage` hands the POST to `serveForm` (`ui/formserve.go`): the page
function (404), then body, limits and decoding in one step (413/400), then
the function. The page function moved before the body: both refuse before
the function runs. `ui.Page` outside a tree runs the same checks itself for
a POST with `_form`; a POST without `_form` to `ui.Page` renders the page as
before forms, so existing handlers keep working. The not-found handler of a
tree (`RouteNotFound`) answers a POST with its 404 page, as before.

In a shard rendered again the request is the shard request, so `Attrs`
writes `action="?_form=NAME"`; only the runtime submits such a form, and it
posts to the document's URL.

Alternative: `/_templstack/form/NAME`. Rejected: a failed submission would
need a redirect back to the page with the outcome in a flash cookie
(`add-sessions`), or would render a page under a framework URL where relative
links break and reload re-posts to the wrong place.

### 6. Answers

| Request | Success | Failure | Other |
| --- | --- | --- | --- |
| document submit (no `X-Templstack-Request`) | 303, `Location` | 422, the page rendered again, `no-store` | 400/403/404/405/413/415 plain; panic or non-`Invalid` error: plain 500 (as built: no error page) |
| runtime submit (`X-Templstack-Request: 1`) | 204, `X-Templstack-Redirect`, `no-store` | 422, `application/json` `{"errors":{"Email":"is taken","":"..."}}`, `no-store` | the same statuses, plain, no body detail |

Success destination: `cx.Redirect(to)` with the destination rule of
`add-redirects`; without it, the page's own URL without `_form` (post,
redirect, get: a reload never posts again), its query escaped as the
redirect rules escape one (a browser sends `\` raw), worked out before the
function runs: longer than 4096 bytes, it is a 414, unlogged, and the
function does not run. A refused destination is a logged 500.

Failure: `fn` returned only `ui.Invalid` errors (walked through
`errors.Join` trees). An `Invalid` naming no field path of `T` is a
programming error: logged 500. The first message of a field wins. Any other
error, or a mix, is a logged 500 with no detail: fail closed.

The 422 render: the outcome (form name, decoded `T`, errors) goes into the
render context before `page(r)` renders; `Error` and `Values` read it. As
built: the outcome is a value of the request's context
(`render.WithFormOutcome`, `internal/render/form.go`), so `context.go` is
untouched; `serveForm` returns the request carrying it and `servePage`
renders as for GET, `renderPage` taking 422 as the status of a render that
shows an outcome. A cookie the function set before a 422 is kept, one rule
for functions with `cx.Fail` and a 4xx; only a 5xx drops cookies
(`add-sessions`). Every answer is `no-store`.
`X-Templstack-Page` stays `GET`/`HEAD` only. A redirect inside that render
(`ui.Redirect`) wins, as `add-redirects` says.

### 7. Enhanced submission

`Attrs` writes the marker `data-ts-form="TOKEN [NAME]"`. The runtime binds a
`submit` listener that runs after the element's own handlers and:

- does nothing when the default was prevented, or the submitter has its own
  `formaction`, `formmethod`, `formenctype` or `formtarget`, or the form a
  `target` other than `_self`, or a method other than post (a GET form is
  `add-navigation-hooks`'s): the browser submits;
- ignores the submit (prevents it) while one of this form is pending;
- builds `new URLSearchParams(new FormData(form, submitter))`, checks the
  limits, posts it to the document's URL without hash with `_form` set,
  through the runtime's `fetch` (so fetched pages are forgotten, as for
  procedures), `mode: "same-origin"`, `redirect: "error"`;
- 204 with `X-Templstack-Redirect`: errors cleared, `go(dest)` (push; a
  destination equal to the current URL replaces), `Pending()` true until it
  shows, as a redirected procedure call; a destination the navigation
  refuses (`follow` resolves to false) sets `Failed()` to `redirect
  refused`;
- 422: the form's errors replaced, focus moves to the first control of
  the form, in document order, whose name has an error, when focus is still
  in the form or on the body;
- other statuses or network: `Failed()` as for procedures (`status 400`,
  `network`), errors kept; a malformed answer `malformed response`; over the
  limits nothing is sent and `Failed()` is `too large`.

As built: the listener is bound on the form element; the runtime binds the
marker `data-ts-form` last among an element's markers (`bindElement`), so the
element's own submit handlers run first. It goes through the page's `fetch`,
which forgets fetched pages when sent and answered.

Values need no update: the fields keep what the visitor typed. The form
element is never replaced, so focus and the caret stay unless moved.

### 8. Form state in the browser

Per page and per form name, like procedure state: errors (a map), pending,
failed. A form value captured by an expression is a capture of kind `F`
whose payload entry is `[NAME, ERRORS]`; the page's state starts from the
first such entry. In a shard response the entry never changes the page's
state, and bindings in the new content show the page's state.
`f.Error(x)` translates to `$f.error(x)`, `Pending` and `Failed` as for
procedures; `Values` and `Attrs` inside a reactive expression are refused.

### 9. Generator checks

- `f.Attrs()` only as a direct spread on `<form>`; that form may not have
  `method`, `action`, `enctype` or a second `Attrs`.
- A constant argument of `f.Error` must be `""` or a field path of `T`:
  `Signup has no field "Emial"`.

### 10. Security

- Cross-site: `http.CrossOriginProtection` plus the `Sec-Fetch-Site` check,
  as protected endpoints; a plain form cannot add a header, and needs none.
  Requests without `Origin` and `Sec-Fetch-Site` (non-browsers) pass, as
  for endpoints; they carry no visitor's cookies by accident.
- Reflection: errors and values are written by templ escaping on the server
  and as text in the browser; the JSON answer holds only error messages,
  never submitted values. `Values` returns the password too: the docs say
  never to write it back.
- The handler runs for anyone who can load the page: it validates and
  authorizes, as a procedure does. A guard written as a component of the page
  (`ui.Redirect` in a layout) does not cover the handler; middleware does.
- Double submit: the runtime ignores a submit while one is pending. Without
  JavaScript two posts can arrive; handlers that must not repeat use their
  own key.

### 11. Shared tables

`browser/testdata/forms.json`: limits; valid and invalid error keys (field
paths); answers (status, headers, body) with the runtime's reaction (errors
set, go, failed text, malformed). Read by Go tests (the server writes those
answers) and node tests. As built: no rows in `protocol.json`; every form
answer is in `forms.json` (answers the server never writes carry
`"server": false`), so the strict readers of `protocol.json` are untouched.
Field paths are ASCII (`[A-Z][A-Za-z0-9_]*` segments), which keeps the key
rule one regular expression on both sides.

### 12. Forms are guarded by their package's chain (security review)

As built after review: the page that a form is posted to says nothing about
the form, since any form can be posted to any page. `NewForm` attributes the
form to the chain of its creating code's packages (`attribute`, as for
procedures and shards); `serveForm` answers 404, before the body is read,
when the chain that ran for the request (the "chain ran" key the innermost
handler of a composition sets) does not start with the form's chain, the
rule `checkPlacement` applies to a placed shard; `ref.FormRef` panics there
(through `render.FormPlaced`), so a guarded form on an unguarded page fails
at render. The page's own middleware still wraps the submission.

## Risks / Trade-offs

- [`_form` in the address bar] After a failed submission without JavaScript
  the URL shows `?_form=signup`. → Harmless on GET; documented.
- [Page function before the handler] A Go page function's eager work runs on
  every submission. → Needed to refuse paths that name no page; templ pages
  cost nothing until rendered.
- [Generated handler change] Trees must be regenerated. → `templstack dev`
  regenerates; a stale tree answers 405, failing closed.
- [`add-middleware` edits the same generated registration lines] → Built
  after it; the POST registration reuses its `Behind(chain, Route(...))`
  handler. `behind` (`ui/middleware.go`) translates a middleware's 3xx for
  a runtime form submission too: its `page` condition gained one line (a
  POST with `X-Templstack-Request: 1`), so the 204 answer also carries the
  page header, which the runtime ignores there.
- [Concurrent spec edits] `add-middleware` may also modify the routing
  requirement "Generated handler". → Merge at archive; this change only adds
  the POST sentence and one scenario.

## Migration Plan

Additive. Generate the route tree again. Rollback: drop the POST
registrations; forms then answer 405.

## Decided Questions

All are decided: the project owner approved the recommended answers.

1. **Where does a form post?** Decided: the page's URL with `?_form=NAME`.
2. **How do submitted values reach the template?** Decided: typed
   `f.Values(initial T) T`.
3. **Success without `cx.Redirect`?** Decided: 303 (204 for the runtime) to
   the page itself, without `_form`.
4. **`multipart/form-data`?** Decided: 415.
5. **Field-error texts of decoding:** Decided: fixed English (`is not a whole
   number`, `is not a number`).
6. **Unknown field names:** Decided: 400.
