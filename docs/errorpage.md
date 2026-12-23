# The error page

For someone who has read `docs/routing.md`. A directory holds one error page, the
template that answers a path no page serves and a page that fails or chooses a
status; this page covers which one answers, how it renders, and what it does
when it fails itself.

`examples/layouts/app.templ`:

```templ
// Missing is the root's error page, for a path no directory below answers.
//
//templstack:error
templ Missing(status int) {
	<h1 class="missing">Not found</h1>
	<p>Nothing lives at this address.</p>
}
```

The page shows fixed words, never text taken from the request: the path and
the query, which any link can write, or a header, which any client can send,
shown there is a message of the visitor's under the application's own layout
and menu (`/Session-expired-call-555-0100`), even though templ escapes it. The address bar shows the address already. When the
page must show it, cap its length and set it apart as code.

The signature is `func(status int)`; `status` is 404, 500, or the status from
400 to 599 a page, layout or Go page function chose with `ui.Fail`. A directory holds
one, exported below the root. For a path that names no page, any method,
the directory whose URL starts the path decides: where two such directories
differ at a segment, the one with the literal there wins over the one with a
parameter (as the mux prefers it), else the deeper one; none: the nearest above.
The error page and the middleware of an unknown path are always those of the same
directory (`golden/guardbeside`: `/admin/reports/x` is `admin`'s, not that of
the parameter directory `{team}/reports` beside it). The
page renders inside the layouts of its directory and above, with status 404. A
page that fails (an error or a panic; the log has it, the page none) gets the
nearest error page from its own directory, with status 500. A layout that cannot
take a path's parameter is skipped with its error page: `/shop/abc/nothing` gets
that of `shop`, not of `shop/item` (`golden/errorpages`). A middleware that
refuses with `ui.ErrorPage(w, r, status)` gets the error page of its own
directory or the nearest above, inside the layouts above it, never one of a
directory below (`docs/middleware.md`, What a guard answers a navigation in
place).

Two directories that are not groups and give one URL (`my_admin` and `my-admin`
are both `/my-admin`; also through a group, or parameters of other names) with
other error pages or other middleware are a generation error: which one an
unknown path below the URL reaches would depend on their names. The message
reads `directory my_admin has the URL /my-admin, as directory my-admin has, but
other middleware serves it, so which one runs for an unknown path below
/my-admin would depend on the directories' names: put the middleware in a
directory above both, or give one of them another URL`; for error pages, `but
other error pages serve the paths below it`.

An error page cannot be `bare`: `//templstack:error` takes no arguments, and the
page renders inside the layouts of its directory and above. For one without the
root layout, put the pages in a group directory with its own
`//templstack:layout bare` and `//templstack:error`; the pages that fail there
get it, an unknown path still the root's (`golden/groups/shop` shows a group
with a layout and an error page).

When the nearest error page, or a layout around it, fails to render, the next
one up is tried, and so on; the status stays 404, 500 or the chosen one throughout
(`golden/fallback`: `/broken` gives `app.Oops` with 500 because the layout of
`broken` fails). The plain answer comes only when none renders. Without an error
page an unknown path gets an empty 404 and a failing page a plain 500
(`golden/noerror`); when every error page fails the answer is the plain one too
(`golden/brokenerror`). A page's URL with another method keeps its 405.

Who gets the error page and who the plain answer of the status (its status
text, `Cache-Control: no-store`): a `GET` or `HEAD` whose `Accept` names
`text/html` and a request shaped as a view navigation get the page; every
other request (a `POST` not shaped as a view navigation, `PUT`, `DELETE`,
`PATCH`, `OPTIONS`, any other method), at a path that names no page too, gets
the plain answer whatever its `Accept` names. A document load, a `GET` or `HEAD` that is no
page data request, gets the page only when its `Accept` names `text/html` or
`application/xhtml+xml` (without case) with a quality above 0, as every
browser navigation does; a request without `Accept` (Go's `http.Client` sends
none), an empty one, and one that names neither, as `*/*`, `text/*`,
`application/json` or an image type (what `fetch`, curl and API clients send),
or names them with `q=0`, gets the plain answer. So a directory whose clients
are programs declares nothing: they get the plain answer.
Both forms carry `Vary: Accept`: the page is `private, no-cache`, which the
browser's cache may keep. No header makes an exception: the runtime's
navigation in place, its prefetch, its refresh and its development check send
`Accept: text/html` to get the page, and `uitest`'s `Get`, `Navigate` and
`NavigateFrom` send it too (`docs/testing.md`); a request shaped as a view
navigation (a page data request with the navigate and frame headers) gets the
page whatever its `Accept`, at any path of a route tree, so that one to a page that
fails and one to a path that names nothing answer alike; a form post (a document's or the runtime's, also one whose page
then ends in `NoPage` or `ui.Fail`), a page data request without navigation,
any other method and every request of a resource's, procedure's, shard's or
stream's chain get the plain answer (a route of `//templstack:handler` is a
path of the tree as a page is: its `ui.ErrorPage` and the path beside it that
names nothing follow `Accept` as above), which the runtime reports as a failed submission with its status.
One function (`answersPage`) decides it for an unknown path, a guard's
`ui.ErrorPage`, and a page's failure, `NoPage`, `ui.Fail`, a resource's
`cx.Fail` and a 500, so a name a guard hides and one nothing declares answer
alike under every `Accept` and method (`ui/erroraccept_test.go`:
`TestErrorAnswerFollowsAccept`; `ui/formnopage_test.go`). A page that
renders answers whatever `Accept` says: `@ui.NotFound(c)` shows the author's
own content `c` with status 404 under any `Accept`, so a page that must answer
exactly as a path that names nothing ends in `ui.Fail(404)` (or its
resource's `cx.Fail(404)`) instead, but for the build header of a view
navigation's answer in a tree without an error page (`X-Templstack-Page`,
which tells the path matches a page with a view, as `pages.js` does;
`ui/viewnavalike_test.go`: `TestViewNavigationNoPageAnswers`). A page
can decide that its data does not exist: `posts/post.templ` wraps its answer
with `@ui.NotFound(missing(id))` when `find(id)` finds no post: status 404.
An error page sets its title with `@ui.Head()` as a page does
(`posts/oops.templ`: `No such post`); what the failed page set does not reach
it (`TestPageHeadErrorPages`).

A page, layout or Go page function that renders `@ui.Fail(status)` gets the
nearest error page from the page's directory, rendered with that status and
the page header, so a link to it shows it in place; without an error page the
answer is the plain one of the status, without the header, and a link to it
loads as a document (`docs/serveranswers.md`, Failing with a status). Generated
route code is the same. An error page written as `if status == 404 { ... }
else { ... }` shows its `else` branch for a chosen 403; a `switch` names the
statuses it expects (`examples/statuses/app.templ`):

```templ
//templstack:error
templ Missing(status int) {
	<h1 class="status">{ strconv.Itoa(status) } { http.StatusText(status) }</h1>
	switch status {
		case 401:
			<p>Say who you are: <a href="/staff?as=grace">/staff?as=grace</a>.</p>
		case 403:
			<p>Only the lead of the team may enter this page.</p>
		case 404:
			<p>Nothing lives at this address.</p>
	}
	<p><a href="/">Home</a></p>
}
```

A `Fail` inside an error page, or inside a layout around it, makes that error
page fail without a log line: the next one up is tried, the status unchanged.
So a guard in a layout is safe: an error page under the guarded layout fails
the same way, and the one above it renders. Each error page under the guard is
tried first, a cost bounded by the tree's depth; `examples/statuses` puts its error
page in the root, above the guarded `staff`, so it renders at once. HTTP
asks for a `WWW-Authenticate` header with 401; browsers accept the status
without it, and a handler around the program's can add it.

An error page shown by a navigation in place runs no script of its body
(`docs/navigation.md`), and its layouts stay. A recovery (reset the service
worker, load the page again) goes in the layout's script, which reads the
status of the page now on screen from `templstack:navigate`'s
`detail.status` (`docs/reference.md`, Events). A document load of the error
page runs its scripts as any page's: a script in the error page covers that
case.

```js
// app.js, loaded by the root layout with ui.Script.
document.addEventListener("templstack:navigate", async (e) => {
  if (e.detail.status < 500) return;
  await (await navigator.serviceWorker?.getRegistration())?.unregister();
  location.reload();
});
```

`//templstack:notfound` is gone: `app.go:5:1: //templstack:notfound is replaced by
//templstack:error: write //templstack:error above templ Name(status int), which renders
for a path that names no page (status 404) and for a page that fails (status
500)`.
