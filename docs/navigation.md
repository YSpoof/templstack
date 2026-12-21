# Client navigation

How links between pages of a route tree (`docs/routing.md`) are followed in the
browser (`browser/navigatePage.js`, `browser/navigateRules.js`,
`openspec/specs/client-navigation/`).

A link to a page of the application is followed without loading a new document,
with nothing written on it: `<a href="/posts">Posts</a>`. The browser learns the
pages from the generated list `/_templstack/pages.js`, the patterns of the route tree
(`/posts/{}` for a parameter, `/files/{...}` for a rest parameter). An entry
that starts with `!` names paths that are never pages: a route tree writes one
for each endpoint that a page pattern covers (`!/posts/feed` beside `/posts/{}`,
`golden/endpoints`), so a link to it loads as a document and the endpoint is
requested once. Among the entries that cover a path, the most specific decides,
as on the server: per segment a literal before `{}` before `{...}`, then a
pattern without `{...}` before one with it, then the `!` entry. A path in
another spelling than the one the server answers (`/%61bout`, lower-case
escapes: docs/routing.md, "Requests") or with a segment that is `%2F` alone is
no page: it loads as a document and meets the server's redirect or 404. One
final slash, not the root's, is left out before matching: `/posts/` and
`/posts` are the page `/posts` in either form of tree (docs/routing.md,
"Trailing slash"), the server redirects the other form, and the runtime
follows that redirect in place, so the address bar ends at the tree's form
(a destination the browser's rule refuses, a backslash or more than 4096
bytes, is answered as a plain HTTP redirect, and the runtime loads it as a
document). The browser need not know the form. Until the list
has loaded, links load as documents. Before the page is ready
(`data-templstack="ready"`, set once `navigate.js` is installed or failed to
load), links and GET forms load as documents, and a redirect answer or
`ui.Go` loads its destination as a document, so a form submitted that early
still ends on its destination (`browser/navigateDocument.js`). Generated routes register the list; a
program without them (one page served with `ui.Page`) calls `ui.RegisterPages`
itself, or has no in-place navigation. Each route tree's handler serves its own
tree's list: in a program of two trees on two listeners, a link from a page of
one to a page of the other matches no pattern, so it is neither fetched ahead
nor in place and loads as a document, which that handler answers with its 404
(`browser/test/navigate.test.mjs`: "a page of another route tree is neither fetched
ahead nor in place"; `ui/internal/treetest`: `TestPageListOfATree`).

When `exprs.js`, `pages.js` or `navigate.js` fails to load at start, as on a
page of the previous build after a deploy that upgraded the framework or
changed those files (`docs/serviceworker.md`, Updates and deploys), the page
reloads once,
through the leave guard; a hidden page waits until it is shown, and a page
whose document load is under way (a redirect answer that came first) does
not reload. A second such failure within a minute, or a page without
`sessionStorage`, stays, and the console says what failed. Without
`navigate.js` the bindings work, and links, GET forms, `ui.Go` and redirect
answers load documents. Without `pages.js` the bindings work and every link
loads as a document. Without `exprs.js` nothing is bound: the page is plain
HTML, its links and forms work as without JavaScript, and the console reports
`templstack: start failed` once. A code module of a section behind middleware
that the page names (`docs/middlewarecode.md`, Code behind middleware) loads beside
`exprs.js` and fails as it does. `dev.js` and the service worker's module never
reload the page (`browser/test/runtime.gone.test.mjs`). A page that stays
without them tells the visitor nothing, and the application gets no event
to listen to: for the runtime the page is plain HTML.
When a module of the runtime's own start-up graph fails to load (a network
change while the page loads, a dropped connection), none of the runtime runs:
`recover.js`, a deferred classic script `ui.Scripts()` writes before the
runtime's, then reloads the page once, when it is shown, under the same limit
of one reload a minute per tab. A page rendered for a POST (a form's
submission) has no such script, so a reload never sends the form again.
Avoid the case instead: roll a framework upgrade out with session affinity
or cut over at once (`docs/deploying.md`).

A click fetches the destination and replaces the document's head region (its
title and description) and body (the page region alone, when the layouts are the
same: `docs/layouts.md`), when its head digest matches the current one. The address bar shows the destination, a
history entry is added (an entry is its address's text, as in a normal load: a link to the
address on screen, as written, replaces the current entry; a link to any other text adds one, also
when only the order of its pairs, URL-state keys or a fragment differ, and when a redirect brings
it back to the address on screen), and the markers in the new body (region) are bound as after a normal
load; those in the head are not bound again, and scripts in the destination's body
do not run (such a page needs `data-templstack-reload` or another head; a script of
the layout learns what was shown from `templstack:navigate`, whose `detail.status` is the
answer's status: `docs/errorpage.md`). A path that
is not a page (a file, an endpoint) loads as a document, and every link works
without JavaScript. `data-templstack-reload` on a link or ancestor always means a
normal load (`examples/navigation/app.templ`); no value turns navigation back on. Use it
for a page whose response needs its own headers (a security policy, a download), and
for a path a page pattern matches but another handler serves.

Back and forward show the earlier page in place, at its earlier scroll position;
a new navigation scrolls to the top or to its fragment. When the layouts stay,
the elements around the page region that scroll it (computed `overflow` of
`auto`, `scroll` or `overlay`, up to the `body`) follow the same rules, their
earlier positions kept in memory per entry (`docs/layouts.md`). The runtime leaves a
click to the browser when a modifier key is held, for a non-primary button, a
`download` link, a `target` other than `_self`, `rel="external"`, another
origin, or a URL that differs only in its fragment.

A page of this application is a response with the header `X-Templstack-Page: BUILD`,
sent for `GET` and `HEAD`; its script element has `data-templstack-build="BUILD"`.
The runtime shows a fetched page in place only when the header equals its own
build: another handler's HTML, or a page of a newer build after a deploy, loads
as a document. BUILD hashes the runtime modules, `exprs.js` and `pages.js`, every
route tree's too with its code modules, and the program's digest, so a late `ui.RegisterPages` changes
it; it is one value for every handler of the program, so a page of one tree is
never refused as stale by its own handler (`TestOneBuildValueForEveryHandler`).

A page that announces the service worker (`docs/serviceworker.md`) registers it
only where the browser offers service workers: on plain HTTP other than
`localhost`, `navigator.serviceWorker` is absent and the page registers nothing
and reports nothing (`browser/test/workerRegister.test.mjs`: "a page on plain HTTP,
where the browser offers no service workers, registers nothing and reports
nothing").

By default a link followed in place is fetched ahead on press: when the primary
button of a mouse or a pen goes down on it without modifier keys. A click fires
on release, 50 to 150 ms later for a mouse, and uses the page fetched meanwhile.
A press that does not become a click (a drag, the pointer moved off the link, a
handler that prevents the navigation) costs one request whose page is kept, as
any prefetch, for 30 seconds. A touch start does not fetch by default: it cannot
tell a tap from the start of a scroll.

Every trigger fetches the request the click would send. For a page the server
renders that is the page's `GET`. For a page the browser renders from its view
(`views` in `pages.js`, experimental; `docs/pageviews.md`) it is the view's
page data request, the `POST` that returns the frame document and the results
of the view's reads, no `GET`: its module loads first when it has not yet. The
click takes that answer and the view renders the page in the browser. The
answer was asked for the layouts and the visitor on screen then; when a
navigation since changed either (another frame, a sign-in shown), the click
drops it and sends the data request again.
Once `pages.js` names views, a link written in the other form of its page's
address (`/y` in a tree whose addresses end in a slash, `/x/` in another) is
fetched ahead at the address the server answers, `/y/` or `/x`, where its click
asks too: one request for both, not the redirect and then the page.

`data-templstack-preload="hover"` on a link or an ancestor also fetches the
destination when the pointer rests on the link for 80 ms or on touch start; a
click within 30 seconds uses it; nothing is fetched, on press either, when the
visitor asked to save data. `data-templstack-preload="off"` on a link or any
ancestor turns every prefetch off, the press's included (on `html` or `body`:
for the whole page); a `hover` below it does not turn it on again. A procedure
call or shard request empties the fetched pages and views' data, when sent and when answered,
and so does the tab shown again (`visibilitychange`): a sign-in or sign-out,
here or in another tab, is never hidden by a page fetched before it
(`docs/sessions.md`), but for the destination of a navigation under way,
whose copy it keeps: a leave handler's call (Leaving a page, below).

`hover` also fetches when the keyboard gives the link focus and the link keeps
it for 80 ms (`:focus-visible`; a focus a pointer gave does not count, its click
follows anyway). `data-templstack-preload="visible"` fetches on all of those and
also once the link has been in the viewport for 200 ms, at most once per page
shown, with low request priority where the browser has it; links in a shard's
new content are watched too. Any other value, empty included, fetches on press
only, as no value does.
At most 2 prefetches are under way at once, those of a pointer, a press, a touch or a
focus before the waiting `visible` ones, and at most 8 `visible` ones per page
shown; what still waits is dropped when a navigation starts. On a connection
the browser reports as `slow-2g` or `2g`, `visible` acts as `hover`. Nothing is
fetched ahead for a link to the URL on screen, whose click must get a fresh
page, nor for a link that is not followed in place when its trigger arms or
fires (a `data-templstack-reload` added meanwhile, say). A prefetch runs the
page on the server as a click would, so pages must be safe to fetch (`GET`), and
`visible` multiplies the requests: keep it for obvious next steps, such as a
list of results.

A prefetch carries `X-Templstack-Prefetch: 1` beside `X-Templstack-Navigate: 1`,
the press's and a view's data request included, so a server can leave it out of its analytics and rate
limits. Most mouse navigations now arrive as one: their click sends no second
request, so a page view counted only without the header misses them. It
must not answer it differently: a prefetched answer is shown as the page when
the visitor clicks. The one exception is `204 No Content` without
`X-Templstack-Redirect`: "not fetched ahead". The runtime drops it, reports
nothing, and the click fetches the page. The framework gives this answer to
a prefetch while a flash message waits in its cookie (`docs/sessions.md`,
"Flash messages"): it does not render the page and leaves the cookie alone.
The click then fetches the page, which shows the message. A prefetch that has not answered within 30 seconds is
aborted.

To the server a prefetch is the page's request that the visitor may never
follow; `ui.IsPrefetch(r)` tells it (and the browser's own `Sec-Purpose:
prefetch` request for a link) from a navigation. It is true for a `GET` or
`HEAD` that carries `X-Templstack-Prefetch: 1`, with
`X-Templstack-Navigate: 1` (as the runtime sends it) or without, for a page
data request (`ui.IsDataRequest`, a view navigation's included) that carries
it, in the middleware of each resource that request reads too, and for a `GET` or `HEAD` whose `Sec-Purpose` is `prefetch`, also with a
parameter, as the browser's prerender sends it (`prefetch;prerender`). It is
false for any other `POST` and any other method, for `Sec-Purpose: prerender`
alone, for the older `Purpose` header, and for a view navigation sent by a
click. Its answer is what the click shows, once and without a second request,
the page or the view's data alike, so what a middleware or page skips for a
prefetch is not done at the click either: do not move a side effect to the
click, drop it from `GET`. The `204` decline of a prefetch while a flash
waits covers the page data request too.

A `GET` page must never change state: a prefetch runs it without a click, and
with `visible` without any intent, and pages fetched ahead are kept for up to
30 seconds, also after a page shown in place changed the session. Sign-out and
every other change are procedure calls or form submissions
(`docs/sessions.md`). Whether a link is watched for `visible` is decided once,
when its part of the page is bound: a `data-templstack-preload="visible"` that
a binding sets later on the link or an ancestor is not watched; hover, press,
focus and touch read the attribute when they happen.

The destination loads as a document when the network fails, the response is not
HTML, its body holds a `noscript` (parsed with scripting off, as navigation
parses, its content would be markup that a load reads as text; a `noscript` in
the head is removed from the text first; `templstack generate` warns at a
`noscript` outside `head`), or it answers with an HTTP redirect (never followed: the target might be
an endpoint that must run once; a page's own redirect is the 204 answer
described under Redirects, which is followed). An HTML response with an error status, such as the
error page, is shown in place. That holds for any status of a rendered page:
404, 500, or the one a page or layout chose with `ui.Fail(403)`
(`docs/server.md`); the error page carries the page header, so it is shown in
place with the link's URL in the address and a new history entry, under both
drivers. A plain answer, sent when no error page renders, carries none and
loads as a document, which shows its status text
[`browser/test/navigate.fail.test.mjs`; the integration application's staff room,
`internal/integration/drivers/more.js`]. The runtime uses the Navigation API where it can
intercept navigations, else the History API, with the same behavior
(`openspec/changes/archive/2026-12-12-add-navigation/design.md`): the fetch comes before the
address changes (Chrome 141, Firefox 147 and later) or, without that (Safari
26.2), after it, and a failure then reloads the page. The versions are those of
MDN's browser compatibility data: the Navigation API from Chrome 102 (`intercept()`
from 105), Firefox 147 and Safari 26.2; the precommit handler from Chrome 141 and
Firefox 147, in no Safari (Chrome's release notes for 141 name it). Run: headless
Chrome, once with each driver; Firefox and Safari only read from documentation.

Limits: an application mounted under a path prefix (`http.StripPrefix`) gets no
in-place navigation, since the page list holds paths without the prefix: its
links load documents. State is not kept across pages, but the layouts' state
is (`docs/layouts.md`). A navigation copies the
`html` element's attributes (`lang`) but not `data-ts-*` ones, nor the
runtime's marks `data-templstack`, `data-templstack-pending` and
`data-templstack-busy`; bindings on
the `html` element are not supported.

The head region is what the server writes at the end of the head between
`<!--ts^ TOKEN-->` and `<!--/ts^ TOKEN-->`: the page's `title` and descriptive
`meta` elements and what `ui.Head` set (`docs/templates.md`). When the live head
and the destination's each hold one well-formed region (one start and one end
marker, in that order, both direct children of `head`, each with its own page's
token), the live region, markers included, is replaced with the destination's
and nothing else in the head changes, so what scripts added stays. Otherwise,
as when a layout writes body content in its head and the parser puts the region
in the body, only the title is copied (`browser/test/navigate.head.test.mjs`).

Whether a page is shown in place or loaded as a document is decided by a digest of
its head. The server writes it on the framework's script element
(`data-templstack-head`, `ui/head.go`); two pages swap in place when their digests
are equal; the runtime does not inspect the head (so a deploy that changes the
hash of a `ui.Files` set whose scripts or stylesheets the head loads makes the
next navigation from an old page a document load: `docs/files.md`). In the
digest: script sources,
`base`, inline `style` and `script`, stylesheet links, some `meta` elements, and
the values of the response headers `Content-Security-Policy` (without `'nonce-…'`
sources) and `X-Frame-Options`. Left out: `title`, comments, white space between
elements, other links, descriptive `meta`, and the value of a `nonce` on `script`,
`style` and `link`. So pages that set other titles and descriptions with
`ui.Head` swap in place. Attribute order and white space inside a tag count; a reactive
attribute on a head element does not change the digest.

A `meta` element counts unless it has no `http-equiv` and all of its `name`,
`property` and `itemprop` attributes only describe the page (`description`,
`keywords`, `author`, `generator`, `robots`, `title`, `application-name`,
`google-site-verification`, `apple-mobile-web-app-title`, any `itemprop`, and
names starting with `og:`, `twitter:`, `article:`, `profile:`, `book:`,
`music:`, `video:`, `product:`, `citation_`, `dc.`, `dcterms.` or
`msapplication-`). So a Content-Security-Policy, a refresh and `viewport` count.
A `link` counts when it loads a stylesheet: its `rel` holds `stylesheet`, it has
`as="style"`, or an event attribute such as `onload`; icons, `canonical`,
`manifest`, `modulepreload` and preloads of scripts or fonts do not. A page
without a head element has no digest and loads as a document.

The answer to a navigation in place (`X-Templstack-Navigate: 1`, a prefetch
included) leaves out the module preload links of `ui.Scripts`, which the runtime
that asked has loaded already; the rest of the page, the digest included, is
the document's. So page answers to `GET` and `HEAD` carry `Vary:
X-Templstack-Navigate`, and a cache must not hand the short form to a document
load. A cache or CDN that ignores `Vary` on this header and does: the document
still works, its modules only load later, without preloading.

A destination whose code is in modules (behind middleware not marked
`publiccode`) names them in its
signal table (`docs/middlewarecode.md`, Code behind middleware): the runtime loads
those this document has not loaded yet after the page arrived and before the
swap, so the swap and the binding still run in one task; a page taken from the
pages fetched ahead, a back or forward and a refresh of the page wait the same
way, and a fetched-ahead page's modules load only when it is shown (the pages
are kept as text). A module that fails to load makes the navigation a document
load of the destination.

The head of a page should be the same on every request: inline script or style
text that differs per request (a timestamp, a per-user value) gives every page
another digest, so links to it always load a new document. Put per-request data
in the body.

So pages that share a layout swap in place (`examples/layouts`: all but the `bare`
print page, which has head resources of its own). Styles or scripts that other
code, a tag manager or an extension adds to the live page change nothing.

Without the Navigation API, an entry pushed through a reference to `pushState`
taken before the framework's script loaded cannot be told apart from another
page's entry: back or forward to it loads the document. Entries your own code
makes with `pushState` and `replaceState` belong to the page that was shown and
are left to your code on back and forward. The framework adds a member `templstack`
to plain-object history state and never touches other state: do not use it.

## Layouts stay on screen

A navigation in place to a page of the same layouts replaces the page region
alone; the layouts stay with their state: `docs/layouts.md` (the rule, what
stays, a layout's shards, leave work and guards, what an application sees).

Focus: after a swap of the page region alone, an element of the layouts
that had the focus keeps it (the clicked link of a kept nav); under the
Navigation API the browser's focus reset moves it first and the runtime
focuses it again, with its text selection, which fires a blur and a focus
event (`browser/navigateSwap.js` `refocusKept`). Focus on the body or inside
the replaced region is not given back. A body swap drops the focus as before:
under the Navigation API the browser's reset moves it to the page's
`autofocus` element or the body, under the History driver it falls to the
body. The runtime announces nothing, so a screen reader stays on the kept
link and does not read the new page by itself.

## Replacing entries and keeping the scroll position

`data-templstack-replace` on a link, a GET form or an ancestor, with any value:
the navigation in place replaces the current history entry instead of adding
one (a tab bar, a filter), and a fallback document load replaces it too.
`data-templstack-noscroll`: the destination is shown at the current scroll
position instead of the top or its fragment (a pager); going back to the entry
it left restores that entry's own position. No value turns either off below,
and both act on navigations shown in place only.

## GET forms

A `<form method="get">`, or one without a method, whose action is a page of the
list is followed in place: its fields become the action's query
(`application/x-www-form-urlencoded`, a file as its name, line breaks as CRLF,
the action's fragment kept), the submitter's `formaction`, `formmethod` and `formtarget` counting
first, as in browsers. An entry is added, or the current one replaced for the
URL on screen or with `data-templstack-replace`, and the form carries
`data-templstack-pending` while the destination loads. The browser keeps POST
and `dialog` forms, a target other than `_self`, a form with
`data-templstack-reload` on it or above (use it for a form whose answer is a
download), a submission the application cancelled, a submit event a script
dispatched (`requestSubmit` is followed), and an action that is not a
page of this origin
[`browser/getForm.js`, `browser/testdata/getforms.json`]. The runtime takes a
GET form, and a link with `data-templstack-replace`, on the window after the
handlers of the element and the document: a cancel there is honoured, one by
a window-level listener registered after the runtime comes too late.

## Leave guard

`{ ConfirmLeave(dirty.Get(), "Discard your changes?")... }`, spread directly on
any element, guards the page while that element's part of the page lives and
the condition is true. The message is rendered once on the server (it can be
localized; it cannot read state). With several guards true, the first in
document order gives the message. While a page region is on screen
(`docs/layouts.md`), a link, a GET form or a go asks the region's guards
first and a layout's only once the layout is replaced: the answer shows a
body swap, or the navigation falls back to a document load; a back or
forward asks every guard first.

| Navigation | Navigation API driver | History driver |
| --- | --- | --- |
| link, GET form, `ui.Go`, `ui.Replace` | `confirm(message)` first (a layout's once the answer replaces it); Cancel keeps page, address and history | the same |
| back, forward, `ui.Back` | asked when the browser makes the `navigate` event cancelable, every guard at once | never asked: `popstate` comes after the address changed |
| link with `data-templstack-reload`, another origin, a reload, closing the tab | the browser's own `beforeunload` dialog | the same |
| redirect of a procedure, a shard or a form | never asked, also when it loads a document | the same |
| fragment link | not asked: the page stays | the same |

The condition is read when the navigation starts: a handler that runs
`dirty.Set(false)` and then `ui.Go("/posts")` is not asked. It reads what the
signal shows, an optimistic guess included (`docs/reactivity.md`): a guess
of `true` guards the page until the guess is taken back. `ui.Go` resolves to
false when the visitor kept the page. The window has the runtime's
`beforeunload` listener only while a guard is true, since in some browsers a
page with one never enters the back-forward cache.

What cannot be stopped: back and forward under the History driver; a traversal
the browser does not let be cancelled (a same-document back is cancelable at
most once per user activation, and some traversals across documents never are);
a document unload in a browser that shows no dialog (no user activation since
the page loaded, many mobile browsers); the page discarded by the browser. A
document load the runtime starts itself (the fallback of a navigation the
visitor accepted, a redirect, a reload because the address already moved) is
not asked again; when its answer keeps the document (a download, a 204, a
load the visitor stopped), the browser's dialog is back at the next pointer
press or key on the page, or the next navigation in place. The runtime's
callers that follow a server's redirect pass `redirect: true` to `go`
(`browser/expr.js`), which never asks.

## Leaving a page

Something can run before a page is left in place, while its elements and
signals still exist, without asking anything: keeping an unfinished form as a
draft, say (`examples/leave`). A layout's leave handler runs only when the
layout is replaced (`docs/layouts.md`). `templstack:navigate` fires after the swap,
when the form is gone, and a navigation in place unloads no document, so the
browser's `pagehide` does not fire either.

```templ
<form { on.Leave(func() { saveDraft.Call(draft.Get()) })... }>
	<textarea { Bind(draft)... }></textarea>
</form>
```

- When: a link, a GET form, `ui.Go`, `ui.Replace`, a redirect of a
  procedure, a shard or a form, back, forward and `ui.Back`, under both
  drivers; after the leave guards let the navigation go, before the swap.
  Not for a prefetch, a move that keeps the page (a fragment, a URL-state
  change, back or forward between entries of the page on screen), a visitor
  who stayed at a guard's question, nor a document that goes away. A
  redirect after the page's own submit (a procedure that calls
  `cx.Redirect`, a form that redirects) leaves the page too: a draft handler
  would keep as a draft the text just submitted, so it skips the save while
  the submit is under way (`examples/leave` layers a signal with
  `SetOptimistic` for that).
- First the runtime fires `templstack:leave` on `document`, a `CustomEvent`
  with `detail: { url, hold }` (`url` the destination; `hold`: below), that
  does not bubble and cannot be cancelled (`ConfirmLeave` is the way to keep
  a page), before the destination is requested. Then the page's `on.Leave`
  handlers start, all together, a microtask after the navigation started:
  after the destination was requested (or its copy fetched ahead taken),
  and after the handler that navigated (`ui.Go("/x"); n.Set(1)`) returned.
  Under the Navigation API a link click starts them before the request, as
  before the option existed. Under both drivers the navigation keeps the
  copy fetched ahead for its destination from the moment it starts: a
  procedure a handler calls forgets the other pages fetched ahead, not that
  copy, so the destination may show what the server rendered before the
  call (a list from before `save.Call()`, a signed-in page before a
  sign-out call). A destination that must be fetched after the handler's
  call needs `on.BeforeFetch` (below). A handler may read and write signals and call procedures;
  it takes no event, and one option, `on.BeforeFetch` (below).
- The destination is fetched at once; only the swap waits, until every leave
  handler has finished or 2 seconds have passed since the leave began,
  whatever their outcome. A navigation the visitor stops, or a newer one
  replaces, stops waiting at once. The pending marks cover the wait: a leave
  call counts toward the busy mark (`data-templstack-busy`) until the
  navigation's own mark goes on the `html` element 200 ms after it started,
  in the same task, so the two never show together and leave no gap; the
  released page's count ends at the swap at the latest, also for a call
  still under way. A failure (a
  procedure that fails, a throw) is reported in the console as for any
  handler and never stops the navigation. Since the destination may render
  before the save, show what a leave handler saves on the page the visitor
  comes back to, or ask for the save first (below).
- Once per leave: a second navigation started during the wait replaces the
  destination and runs nothing again. A navigation that ends with the page
  still on screen (Stop, a refused redirect destination, a download) ends the
  leave; the next navigation is a new one.
- A procedure call a leave handler made is not aborted when the page goes:
  the server completes it also after the limit. Once the page is released
  its answer is ignored (no events, no `templstack:error`, `Failed()`
  unchanged), and a call the handler had not sent yet (after an awaited one)
  is not sent.
- `keepalive`: such a call is sent with it when its body is at most 64 KiB,
  so it also survives a document load. Browsers give all `keepalive`
  requests under way in a document one budget of 64 KiB together: a call
  whose body does not fit what the page's leave calls under way leave of it
  is sent as an ordinary call, without `keepalive`. Keep a leave call's
  arguments small. A call is never sent twice: one the browser refuses
  because other scripts' `keepalive` requests use the budget up fails
  (`network`), as a call that got no answer does: it may have reached the
  server. A leave call that fails while its page is still the current one
  (during the wait, or when the navigation was cancelled or held) is
  reported as any failed call (`Failed()`, `templstack:error`); one that
  fails after its page was released is lost silently: no event, no console
  line. Either way it is not aborted at the release, but a document load (the
  fallback, closing the window) ends it.
- A redirect answer to a leave handler's call is not followed: the call is
  done, the handler stops there, and the navigation keeps the destination
  the visitor chose.
- Call policies: under `ui.Drop` a leave handler's call made while another
  call of the procedure is under way is dropped at once, silently; under
  `ui.Queue` one queued behind a call that follows a redirect waits out the
  limit and is then dropped. A procedure a leave handler uses takes the
  default policy and is called once.
- When the destination loads as a document (another build or head, not a
  page, a network failure), the order is: the event, the handlers, the fetch
  that fails, the wait, the document load.
- Back and forward: the address already shows the destination during the
  wait, under both drivers (with the Navigation API also for links in
  browsers without a precommit handler); the old page stays on screen until
  the swap. A page restored from the back-forward cache, or an entry loaded
  as a document, is no leave in place.
- A handler belongs to its element's part of the page: an element a shard
  render removed does not run it. An element kept whole with `Keep()` is
  never bound, so a leave handler on or inside it never runs; an element of
  the list form (`Keep("open")`) is bound on each page, and its handler runs
  when the page that bound it is left.

### Leave work before the fetch

When the destination's render reads what the leave saves (a stepped form
whose page offers "continue the kept creation?", often the same address), the
page asks for its leave work to end before the destination is fetched:

```templ
<form { on.Leave(func() { saveStep.Call(name.Get()) }, on.BeforeFetch)... }>
```

or, from a page script, holds the event with the promise of its save:

```js
document.addEventListener("templstack:leave", (event) => {
  event.detail.hold(fetch("/draft", { method: "POST", body: text(), keepalive: true }));
});
```

- The navigation then fires the event, starts every handler at once, and
  fetches the destination only once the `on.BeforeFetch` handlers and the
  held promises
  have settled (fulfilled or rejected alike) or 2 seconds have passed since
  the leave began, the same limit as the swap's. A save slower than that
  misses the destination. Handlers without the option start with the event
  as before, and the swap still waits for them.
- `hold(promise)` has the contract of `templstack:beforeshard`'s: any
  listener, any number of times, during the dispatch only; a value that is
  not a thenable is ignored; a call after the dispatch does nothing and is
  reported once in development mode.
- The cost: the navigation waits for the save before it starts fetching,
  one round trip more. Use it only where the destination reads what the
  leave saves; without it the timing is as above.
- Such a navigation never shows a copy fetched before the wait: the pages
  fetched ahead (on hover, focus, touch or in view, at most 8 for 30 s, the
  only cache of pages the runtime keeps) are forgotten when the wait ends,
  and the destination is requested again. Other pages fetched ahead are
  forgotten too. The built-in service
  worker never answers a page fetch. The browser's HTTP cache follows the
  page's `Cache-Control`; a page that read the session is `private,
  no-store` already.
- The leave guard asks first: a visitor who stays causes no leave work. The
  pending mark is on the link from the click and on `html` after 200 ms,
  through the wait. On Back and Forward, and in browsers without a precommit
  handler, the address already shows the destination during the wait. A navigation stopped or replaced during the wait fetches
  nothing for itself; the leave work already started is not undone, and the
  replacing navigation waits for the same work, which does not run again.
- A navigation started inside the dispatch of `templstack:leave` or inside
  a leave handler waits for the leave work and fetches afresh in the same
  way, also on a page that did not opt in.
- Without the option nothing changes from before it existed, except that
  `templstack:leave` is dispatched before the destination is requested
  instead of a microtask after: a listener has to be able to hold it.
- Out of scope: a document that goes away (below) waits for nothing, and
  `ui.RefreshPage` leaves no page, so it runs no leave work.

A document that goes away (a reload, closing the window, a link with
`data-templstack-reload` or to another origin) fires neither: that is the
browser's `pagehide`, where only `navigator.sendBeacon` or a `keepalive`
fetch can still send anything. A hand-written script that wants both listens
to both:

```js
const save = () => navigator.sendBeacon("/drafts", new FormData(document.querySelector("#note")));
document.addEventListener("templstack:leave", save); // left in place
addEventListener("pagehide", save); // the document goes away
```

## URL state

A link, a GET form, `ui.Go` or `ui.Replace` to the page on screen whose URL
differs only in the keys the page declared with `Query` (`docs/urlstate.md`)
is not fetched: an entry is added (or the current one replaced), the signals
are set from the destination, the scroll position stays, nothing is
prefetched, no pending mark is set and the leave guard does not ask, since the
document stays; `templstack:navigate` fires with `detail.swap` `"none"`. Back and forward between such
entries set the signals again and restore each entry's position, without a
fetch. Any other destination, one that changes another parameter too, is
navigated as before. In both drivers "the page on screen" is the URL without
its fragment and without the page's URL-state keys.

Such a navigation fetches nothing, so the server's `if`s and loops on the
value do not run again: a page shows URL state through reactive bindings
(texts, attributes, fields) and shards that take the signal as an argument,
never through structure the server rendered once. An `if`, `for` or
`switch` whose header reads a `Query` signal is rendered again in the
browser (`docs/structure.md`); structure that reads no state, or is marked
`//templstack:static`, stays as rendered.

## Snapshots

Back and forward fetch the page again, so its state starts fresh; values
declared with `Snapshot` (`docs/reactivity.md`) come back. They are stored for
the history entry of the page on screen when it is left in place or the
document is hidden, under both drivers alike (the entry's key: the Navigation
API's, or the History driver's own mark; an entry the application made with
`pushState` stores nothing), and restored after the page is bound when back or
forward shows it, in place or as a document the back-forward cache did not
keep, also when the runtime had to load it as a document (a page it could not
show in place: a one-shot mark in the session storage tells the next document
it came by back or forward). After a document load the server's values show
until navigation runs (the page list loaded); a value the visitor changed
meanwhile is kept. A link, `ui.Go`, a redirect and a reload show the server's values; a
reload drops the entry's record. `ui.RefreshPage` is the exception: it keeps
what the visitor entered into bound controls with an `id`
(`docs/refresh.md`). Moves that keep the page (fragment links,
URL-state changes) store nothing.

## Refreshing the page

`ui.RefreshPage()` and `cx.RefreshPage()` fetch the page on screen again and
swap it in place, keeping what the visitor entered: `docs/refresh.md`.

## View transitions

A navigation in place can be animated from CSS alone, with
`data-templstack-transition`: `docs/transitions.md`.

## Loading and current-page marks

The runtime marks the page so that loading and active states need only CSS
(`browser/navigatePage.js`, `openspec/specs/client-navigation/spec.md`):

- `data-templstack-pending` (empty) on the `a` or `area` element being followed
  in place, from the click until the destination is shown, the navigation
  fails, a newer one replaces it, or it turns into a document load;
- `data-templstack-pending` (empty) on the `html` element while a navigation in
  place is under way, set only once it has lasted 200 ms, so a fast one does
  not flash. Back and forward shown in place count (they mark no link);
  prefetches and moves between entries of the page on screen do not. A second
  navigation moves the link mark to its link and keeps the document's timer or
  mark;
- `aria-current="page"` on every link to the page on screen
  (`docs/currentlinks.md`).

Both pending marks are removed after the destination is shown and before
`templstack:navigate` fires, before any document load (a download, a page of
another build, a refused redirect destination stays on the page and loses them
too), when the visitor stops the navigation, and when a page comes back from
the back-forward cache. Both drivers set and remove them at the same points.

```css
/* A loading bar: only for navigations that last 200 ms or more. */
html[data-templstack-pending]::before {
  content: ""; position: fixed; inset: 0 0 auto 0; height: 3px;
  background: currentColor; animation: loading 1s ease-in-out infinite;
}
/* The link being followed. */
a[data-templstack-pending] { cursor: progress; opacity: 0.6; }
/* The page on screen. */
nav a[aria-current="page"] { font-weight: bold; }
```

CSS can lengthen the 200 ms (`transition-delay` or `animation-delay` on the
bar), not shorten it; the delay is fixed.

Which links are current (a link with a query only where the address holds
its pairs: one pager link per page), `data-templstack-current`, when links are
marked and the author's own `aria-current`: `docs/currentlinks.md`. The
runtime never sets, changes or removes `data-templstack-pending` on an element
that had the attribute before it, and the server writes none of the marks.

## Redirects and navigating from code

A page, a procedure, a shard or a form that redirects is followed in place;
`ui.Go`, `ui.Replace`, `ui.Back` and `ui.BackOr` navigate from a handler:
`docs/redirects.md`.

## Kept elements

`Keep()`, the mark that keeps an element through a shard's
update (`docs/shardstate.md`), also keeps it across a navigation in place
(`browser/keepPage.js`; isolated: `examples/keep_nav/`). The classic case, a
player in the layout that keeps playing from page to page:

```templ
<audio id="radio" src="/radio.mp3" controls { Keep()... }></audio>
```

The rule: an element with a key (`data-templstack-key`, else `id`) marked
with `Keep()` stays the same node, untouched and never bound,
when the destination has an element with the same key and name marked the
same way. The node moves to the destination element's place, which may be
elsewhere in the page (a panel beside the content on one page, below it on the
next); the destination's own element is dropped without ever being connected,
so its frame never loads and its media never plays. A destination that drops
the element or the mark wins. A mark counts only with the token of its
render: on the page left, as it was bound; on the destination, the token it
announces. A `data-templstack-keep` that user HTML writes, or one written by
hand, keeps nothing.

- Matching is by key anywhere in the body (in a region swap, in the two page
  regions alone). A key that any element repeats in
  either body, marked or not, keeps nothing; neither does an empty key, an
  element of another name or namespace, or the attribute on `body` or `html`.
  A kept element inside another kept element goes with the outer one.
- The list form works too: `<details id="menu" { Keep("open")... }>`
  on the destination takes the listed values (or their absence) from the
  element with that key on the page left, which must be marked with `Keep`
  too (either form); the element itself is the
  destination's, bound as usual. The same names as in a shard are kept
  (`class`, `hidden`, `open`, `aria-*` but `aria-current`, `data-*` but the
  framework's); others are refused by `templstack generate`.
- Nothing inside a kept element is bound, before or after the move: no
  handler, signal, effect, procedure, trigger, element reference or shard runs
  there, links inside it get no `aria-current` and are not fetched ahead when
  visible (they still are on hover, and are still followed in place). The
  author's own scripts and custom elements keep working: their listeners and
  properties live on the nodes. Data the element needs from the server comes
  from a shard outside it.
- Every kind of navigation in place keeps: links, back and forward, `ui.Go`,
  `ui.Replace`, redirect answers (against the final destination) and error
  pages shown in place. Nothing is kept when the destination loads as a
  document (another head or build, not a page, an HTTP redirect, a network
  failure), on a reload, or by a navigation superseded before its swap. A
  page restored from the back-forward cache is the whole old document anyway.
  An element is also not carried into a page rendered for another visitor (a
  sign-in or sign-out shown in place): that page shows its own element, which
  starts again.
- An element kept inside a shard's content is kept when the shard is placed
  with `Component`. The server writes that content into its page, so a
  server navigation finds the element there. A navigation the browser
  renders (`docs/pageviews.md`) writes the shard empty and loads its
  content after the swap: the kept elements of the page left that the new
  page does not hold yet wait, out of the document, until every `Component`
  shard the view placed has loaded or failed; each shard's first answer
  keeps those its content holds, and the rest are dropped then. An element
  that waited was out of the document meanwhile, for longer than one task:
  its own scroll offsets are written back, a frame in it reloads
  (development mode says so) and the offsets of containers inside it
  reset; whether a media element in it goes on playing is not measured.
  The content of a `Defer` or `Lazy` shard is no part of the page a
  navigation shows, the server's or the browser's: an element inside it is
  not kept across a navigation, and a later answer of the shard keeps it
  only as a shard's update does (`docs/shardstate.md`). `templstack generate`
  cannot see into a shard's content, so it does not refuse such a page: put
  an element that must survive navigations in a `Component` shard or
  outside the shards.
- Back and forward show the kept element as it is now, not as it was when
  that entry was left: it is the visitor's element, not the entry's.
- Ids inside a kept element travel with it. When the destination renders an
  element with the same `id` outside its kept element, the kept one comes
  first in tree order wherever it stands before it: the fragment of the
  address (`#comments`) scrolls to it and `getElementById` finds it, not the
  destination's own. On the next navigation those keys repeat in the page and
  nothing is kept for them, silently in production (development mode says
  so). Give elements inside a kept element ids the rest of the site does not
  use.
- Focus inside a kept element does not survive a navigation, under either
  driver: focus starts anew, as on any new page, and the next Tab starts from
  the top of the page. The page's scroll rules do
  not change. The kept element's own `scrollTop` and `scrollLeft` are written
  back after the move.

What survives depends on `Element.moveBefore` (Chrome and Edge 133, Firefox
144; not Safari as of December 2026). Without it the runtime removes and
inserts the node in the same task. Measured in headless Chrome
(`browser/e2e/keepnav_e2e_test.go`) for the first rows; the rest as the browsers
document `moveBefore`:

| State | With `moveBefore` | Without |
| --- | --- | --- |
| the node, its attributes, children, properties, listeners | kept | kept |
| typed text and other form control state | kept | kept |
| a media element's position (and playback) | kept | kept |
| the kept element's own scroll offsets | kept | kept (written back) |
| scroll offsets of containers inside it | kept | reset |
| an `iframe`'s document | kept | reloaded |
| focus inside it | reset by the navigation | reset |
| CSS animations, open popover or modal dialog, fullscreen | kept | restarted or closed |
| custom elements | `connectedMoveCallback` if defined, else disconnected and connected | disconnected and connected |

In development mode the console says, once per document, when a kept element
holding an `iframe`, `object` or `embed` was moved without `moveBefore`, and
once per navigation for each reason why an element was not kept. Script that
must react (seek an embedded player again) tests
`"moveBefore" in Element.prototype` itself.

During a body swap, within one task, the document briefly holds the new body
before the old one: a `MutationObserver` sees the new body added before the
old one is removed, and `document.body` is already the new body while kept
nodes move (a custom element's callbacks then see the page that stays).
Nothing paints in between. A region swap keeps the body. With view transitions, give a
kept element its own `view-transition-name` so it moves from its old place to
its new one instead of fading with the page.

Data shown in a page can carry the attribute too: see `docs/security.md`
(Kept elements) before keeping an element on a page that shows user HTML.
