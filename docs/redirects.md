# Redirects and navigating from code

How navigation in place (`docs/navigation.md`) follows a redirect of a page,
a procedure, a shard or a form, and how a handler navigates with `ui.Go`,
`ui.Replace`, `ui.Back` and `ui.BackOr`.

A page that redirects (`ui.Redirect`, `ui.Moved`, `docs/serveranswers.md`) is followed
in place. The runtime fetches a page with `X-Templstack-Navigate: 1`; the
server answers such a fetch with 204 and the destination in
`X-Templstack-Redirect`, beside `X-Templstack-Page`, instead of a 303 or 308
that `fetch` would follow blindly or hide; the route handler's own redirects of
another spelling or the other form of a page's address answer the same way
(docs/routing.md, "Trailing slash"). The runtime follows that answer only
when `X-Templstack-Page` equals its own build, as for any page; without it, or
with another build, the link loads as a document. An HTTP redirect (3xx) of
another handler is still never followed: that link loads as a document, which
the browser then redirects once.

The destination goes through the one function every navigation uses, `go`
(`browser/navigatePage.js`, `navigateApi.js`, `navigateHistory.js`): a page of
the list with the same head digest is shown in place; a path that is not a page,
another head digest (which the server answers `204` without the page, so a
flash the redirect carried waits for that load: `docs/navigation.md`), a
build mismatch or a network error loads it as a document; an absolute `http` or `https` URL (the server admitted its origin,
`docs/securityanswers.md`) loads with `location.assign`. Before that the runtime checks
the destination's form again, by the rule of `browser/testdata/redirects.json`:
anything but a path that starts with exactly one `/` or an absolute `http(s)`
URL is refused with one console error, and nothing navigates.

History: a link that meets a redirect uses its own pending entry, so
`/private` never appears in history, as with an HTTP redirect; the entry holds
the destination. A procedure redirect (`cx.Redirect`) and `ui.Go` push an
entry; a shard redirect and `ui.Replace` replace the current one; `ui.Back`
goes one entry back. A redirect met on back or forward shows the destination in
place and that entry then holds it. Scroll and focus are as for any new
navigation. A redirect that answers a mutation (a form's submission, a
procedure's or a shard's call, a refused request) always fetches its
destination and shows it, also when it differs from the address on screen only
in URL state (`docs/urlstate.md`), which a link would set without a fetch; a
redirect to exactly the address on screen reads that page again. Both drivers behave alike; the Navigation API driver gives the
destination to the browser before the commit where it can
(`NavigationPrecommitController.redirect`), else after the navigation
finished.

A chain of redirect answers is followed in place at most 10 times; after the
tenth the last destination loads as a document, where the browser's own limit
applies. A prefetched destination whose answer is a redirect keeps that answer
for 30 seconds and one click, and its destination is not fetched ahead: a hover
then a click cost one request for the link. A procedure call that redirects
keeps `Pending()` true until the destination is shown or, loaded as a document,
until the page is left. When another navigation takes the redirect's place first
(a link, another part's redirect, a back), `Pending()` stays true until that one
ends: its page shown, its document load left the page, refused, or stopped. The
events of the redirect (`cx.Emit`) are dropped then. A form's submission, a
shard and a resource whose answer redirects follow the same rule. One limit,
with the Navigation API: a navigation the browser handles itself (a link to
another site or to a page the runtime does not list, a form sent as a document,
a back or forward to another document) takes the redirect's place outside the
runtime, and `Pending()` is false at once, while the page is still on screen.

Browser code navigates from an event handler or the function of an `Effect`
(`examples/navigation/app.templ` and `about.templ`):

```templ
<button class="go" { on.Click(func() { ui.Go("/about") })... }>ui.Go</button>
<button class="back" { on.Click(func() { ui.Back() })... }>ui.Back</button>
```

`ui.Go(to)` adds an entry, `ui.Replace(to)` replaces the current one,
`ui.Back()` goes back one, `ui.BackOr(to)` back one when there is an entry
to go back to and otherwise to `to` in place of the current entry (a page
opened by its address goes to its list instead of leaving the site; with
the Navigation API `navigation.canGoBack` decides, without it only an entry
the runtime made in place counts); each starts the navigation and returns,
so the statements after it run. In any other reactive expression they are refused
with "navigating outside a handler"; on the server they panic. An external
URL is accepted only as a constant, which the generator checks
(`ui.Go("https://pay.example/checkout")`); a value computed in the browser must
be a path, and the runtime refuses anything else with one console error.

Without JavaScript a page redirect is a plain 303 or 308 and works; procedure
and shard redirects need JavaScript, as the calls themselves do. A page that
is open when a deploy brings redirects runs the older runtime, which treats the
204 answers of procedures and shards as failures until it reloads.
