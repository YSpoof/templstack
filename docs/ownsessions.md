# An application's own session

For an application that keeps its visitors signed in with a cookie of its own
(set by its own code, a library or a single sign-on proxy) instead of
`ui.StartSession` (`docs/sessions.md`). The framework cannot see such a session
start or end, so the application says it, with two calls: `ui.SessionChanged`
where the session changes, `ui.SessionGone` in the guard that finds none.
`examples/own_session` uses both.

```go
func SessionChanged(w http.ResponseWriter, r *http.Request)
func (cx *Cx) SessionChanged()
func SessionNewsScript() templ.Component
func SessionGone(w http.ResponseWriter, refresh bool)
```

Without the calls nothing changes: the framework never guesses a change or a
missing session from a status, a redirect or a cookie. `ui.StartSession` and
`ui.EndSession` tell their changes by themselves: do not add
`ui.SessionChanged` to them. A guard may call `ui.SessionGone` for either kind
of session.

Two more things the framework does for its own session only: call
`ui.SnapshotVisitor(ctx, id)` in a root middleware, for the public pages too,
with the session's hash, `""` for none known, so that one visitor's snapshots and
layouts never reach the next (`docs/securitystorage.md`, `docs/layouts.md`) and
an old page does not act for the next (`docs/visitorcheck.md`), and set
`Cache-Control: private, no-store` before `next` (`docs/middleware.md`). A
page that names its visitor so tells it to the other tabs as it starts, which
covers many changes; `ui.SessionChanged` covers them all, also from a page
without the runtime.

## Telling the other tabs

Call `ui.SessionChanged` where the application sets, replaces or deletes its
cookie: a sign-in, a sign-out, another account. It works in any handler,
also a plain one beside the route tree:

```go
func logout(w http.ResponseWriter, r *http.Request) {
	// ... delete the session in the store
	http.SetCookie(w, &http.Cookie{Name: "sid", Path: "/", MaxAge: -1})
	ui.SessionChanged(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

mux := http.NewServeMux()
mux.Handle("POST /logout", http.NewCrossOriginProtection().Handler(http.HandlerFunc(logout)))
mux.Handle("/", Handler())
```

A handler beside the tree is outside its cross-site check, hence the standard
library's. The browser's other tabs then drop the pages they fetched ahead, make their
live connection again and ask for every live shard and live resource again, as
after `ui.StartSession` and `ui.EndSession` (`docs/liveshards.md`, Audiences).
They do not navigate for it (`docs/sessions.md`, What navigates a tab nobody
touched).

A change that needs no new cookie, such as one of what the session may see, may be made
in a procedure or a form's function. A `Cx` has no `http.ResponseWriter`: call
`cx.SessionChanged()` there.

```go
var leaveTeam = ui.NewProc0("app.leaveTeam", func(cx *ui.Cx) bool {
	// ... take the account, which the guard put in the context, off its team
	cx.SessionChanged()
	cx.Redirect("/")
	return true
})
```

For the same reason a procedure cannot delete a cookie of `http.SetCookie`: sign
out in a plain handler, as above. An application that sets its cookie with
`ui.SetCookie` may sign out in a procedure (`ui.SetCookie(cx, "sid", "", -1)`),
but the browser holds that cookie as `__Host-sid` outside development mode and `ui.PlainHTTP`: its
guard reads it with `ui.Cookie(r.Context(), "sid")`, never `r.Cookie("sid")`.

- Call either before the answer's status is written: later it does nothing.
  A second call changes nothing.
- `cx.SessionChanged` goes with the cookies of `ui.SetCookie`: an answer with a
  5xx status, a panic's included, and a page render that failed tell nothing.
  It does nothing in a stream after its first frame, on a live connection
  and outside a request.
- `ui.SessionChanged` in a middleware does nothing where nobody gets the
  middleware's answer: the checks of a live connection, and a resource's
  chain run for a page's read.

### How the news travels

No script sees the answer to a link or a form the browser itself sends, so
the request decides the way:

| The request | What `SessionChanged` sets | Who tells the other tabs |
| --- | --- | --- |
| a call of the runtime (`X-Templstack-Request: 1`): a procedure, a form in place, a shard | the header `X-Templstack-Live: reconnect` | the page that asked, at once |
| a navigation of the runtime (`X-Templstack-Navigate: 1`) | the header and the mark, a cookie; `cx.SessionChanged` the header alone | the page that asked, when the answer is the generated handler's; after a plain handler's the runtime loads the address as a document, which finds the mark |
| any other: a plain form, a link, a sign-on callback | the mark | the next page that loads, as it starts |

The mark is a cookie, `1`, with `Path=/`, `SameSite=Lax` and `Max-Age=600`,
without `HttpOnly`, since the page's script reads and deletes it. It holds no
secret: a forged one costs the visitor's tabs one more request for their live
parts, at the pace all such news is held to.

- Its name is `__Host-templstack-news`, with `Secure`, on a TLS connection
  outside development mode, and `templstack-news`, without `Secure`,
  everywhere else. Behind a proxy that ends TLS the request arrives without
  it, so the mark has the plain name: `X-Forwarded-Proto` is never read. The
  page looks for both.
- `ui.SetCookie` and `ui.Cookie` panic for the name `templstack-news`.
- A page shown again from the back-forward cache looks for the mark too.

What loses or delays the news:

- A native 3xx in a plain handler's answer to a call of the runtime: the browser
  follows it by itself and no script sees the header. Redirect such a call with
  `cx.Redirect` or `ui.Redirect`. In a middleware of the tree
  `http.Redirect` is right: the framework turns it into the answer the runtime
  reads (`docs/middleware.md`).
- A `fetch` of the application's own script carries no header of the runtime:
  its answer sets the mark, which waits for the next page that starts, or
  goes after ten minutes. Use a procedure, or load a page after it.
- A browser without `BroadcastChannel`: its tabs hear nothing.

### A page without the runtime

The mark waits for a page with the runtime. When a sign-out lands on one
without it, a `csr=false` page or a plain handler's, include the small script
that does the same:

```templ
//templstack:page csr=false
templ SignedOut() {
	<h1>Signed out</h1>
	<p><a href="/login">Sign in again</a></p>
	@ui.SessionNewsScript()
}
```

It writes one `<script type="module" src="...">`, about 1 KB, with the nonce of
the context (`templ.WithNonce`, `docs/security.md`). Any handler may render
it: its file comes from `ui.Assets`, which the generated handler mounts; a
program without one mounts it at `ui.AssetsPath`.

After `ui.Scripts` in a page of the generated handler it writes nothing, so a
shared layout may hold both, and nothing in a shard's own answer. Beside
`ui.Scripts` in a plain handler's page, or before it, the element is written
and leaves the mark to the runtime.

## The guard's word

A guard that finds no session redirects to the login, and a page that is
already open may never learn of it: at a live connection the guard runs, but
its answer goes to nobody. `ui.SessionGone` is the guard's word to the page:

```go
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account := signedIn(r)
		if account == "" {
			sid, err := r.Cookie("sid")
			// refresh: a session was sent, and it expired or was lost
			ui.SessionGone(w, err == nil && !signedOut(sid.Value))
			if strings.HasPrefix(r.URL.Path, ui.AssetsPath) {
				ui.ErrorPage(w, r, http.StatusUnauthorized) // a part of an open page
				return
			}
			http.Redirect(w, r, loginLink(r), http.StatusSeeOther)
			return
		}
		// ...
	})
}
```

`signedOut` is the application's: whether it ended that session itself (When to
pass refresh). Redirect only a request for a page. The runtime's requests for a
part of an open page (a shard's, a resource's, a procedure's) have their
addresses below `ui.AssetsPath`: answer them 401, or a part may take a tab nobody
touches to the login (Who navigates when).

Call `ui.SessionGone` before the refusal. It sets the header
`X-Templstack-Session`, `gone` or `gone refresh`, and nothing else. The answer to
a page's live connection, and to a change of its names, carries it when the guard
of a live shard of the page refused with it; the guard of a server event or of a
live resource is not heard there: those name data, not a part of the page.

### When to pass refresh

`refresh` makes the page fetch itself again, once: its guard then redirects to
the login, with the page's own address to return to. Pass `true` only for a
session the browser still sent and the server lost, in a restart, or let
expire.

**Never pass `true` when the browser sent no session, or one that was signed
out.** Behind a single sign-on provider the login needs no password: every open
tab would sign the person in again right after they signed out.

That the cookie is there and its session unknown (`err == nil`) does not tell the
two apart. A sign-out ends the session in the store before the browser has the
answer that deletes the cookie: a tab that asks in between still sends the
old one, and so does the browser of a session ended on another device. So
remember the ids of the sessions the application ended, for as long as their
cookies may still arrive, and ask that in the guard, as `signedOut` does above.
`examples/own_session` keeps them for ten minutes, which is enough there only
because each session is ended by the browser that holds it. With sign-out on
other devices keep them for the cookie's whole life, and pass `false` once any
id was dropped early. An application that cannot tell passes `false` behind
single sign-on.

The framework covers that moment only for a session of `ui.StartSession`, ended
by an answer of the same process while the checks of a live connection run. It
does not cover a shard that polls, a connection another process holds, or a
cookie of the application's own.

### When not to call it

- A guard that hides a page behind a 404 (`docs/middleware.md`, What a guard
  answers a navigation in place): the header would tell the hidden name from
  one that does not exist.
- A session store that fails: that is a 503 and says nothing about the session.
  The page ignores the word on an answer from 500 up, but do not send it.
- A visitor who is signed in but may not see this page: a 403.
- A request the guard hands on: a guard that calls it must refuse. The word takes
  the place of the framework's `changed`, by which a page that gets another
  visitor's content stops acting (`docs/visitorcheck.md`).

## What a page sees

The runtime writes an attribute on the `html` element, for styles:

```css
.signedOut { display: none; }
html[data-templstack-session="gone"] .signedOut { display: block; }
html[data-templstack-session="gone"] .inbox { opacity: 0.4; }
```

The attribute has a second value, `changed`: the session is another visitor's
than the one the page was rendered for, and what the page asks to do is refused
until it is refreshed; once it got the other's content it does not even ask. The
framework says it, not the guard, for a page whose visitor is named; the last word of the two counts (`docs/visitorcheck.md`). The
rest of this section is of `gone`.

The page learns it only from the header, on an answer below 500 to a request of
the runtime: a live connection, a shard, a procedure, a navigation. No status
and no refused connection sets it, nor does a page fetched ahead (a prefetch)
or a navigation's check, whose guard says nothing of the page on screen. A
page without a live or polled part asks nothing by itself, so it learns nothing
until the visitor acts. There is no signal and no event for it.

The content stays: hide what the next person at the screen must not read. The
attribute goes when:

- a page is shown, by a navigation, a refresh or from the back-forward cache;
- the live connection opens and keeps a live shard, with no guard's word in its
  answer. A public live shard counts too: on a page whose guarded parts are not
  live, a reconnect takes the attribute away though the session is still gone;
- an answer to this page says that the session changed. When one answer says
  both, gone wins.

### When refresh does nothing

The refresh is for a session the server lost, found by the tab itself. A tab
nobody touched never fetches itself because another tab signed out, so
`gone refresh` only sets the attribute:

- after another tab's news of a session change, from the moment this tab hears
  it, whether or not the page has live parts. Coming back from the
  back-forward cache counts as news. So does the next page another tab opens,
  for a tab told of a sign-in by a header (a procedure, a form in place) and
  for the first page after a plain one that names no visitor. One that does
  (`ui.SnapshotVisitor`) only asks its live parts again, once, for the next
  page of its session: no news, though that one connection is held as below;
- after the server's own `["reconnect"]` frame, which a sign-out in another
  tab may cause ahead of its news and which also ends every connection at its
  maximum age (`docs/liveshards.md`, Causes and retries).

Both last until the visitor acts on the page (a key, a pointer, a click, an
input) or a page is shown by a navigation or a refresh. The live connection's own
answers only mark until such a page is shown, whatever the visitor does, after
news and once a connection made after such a frame was told that the session is
gone. After the frame they only mark until the connection opens again, however
many attempts that takes, or such a page is shown; opened with no guard's word,
it refreshes again for a session lost later. So a server that restarts between
the frame and that open leaves the page marked. An attribute that goes in between
does not end this.

It also only sets the attribute when:

- a leave guard (`ConfirmLeave`, `docs/leaving.md`) is true: the visitor is not
  asked about what they did not do, and keeps their input;
- the page fetched itself for it within the last minute in this tab, across
  documents, so a login that leads back at once cannot loop. The time is kept in
  `sessionStorage`: without it there is no refresh;
- the answer belongs to the fetch of a page, or is a redirect: that leads to
  the login by itself, unless it is not followed;
- another document is already loading.

A hidden page waits and does it once when it is shown, unless a page was shown,
the session came back or news arrived meanwhile.

A poll or a shard's retry may still meet the guard after a sign-out and before
its news: only the guard's 401 with `false` keeps that tab in place.

## Who navigates when

For a tab nobody touches, with the guard above, which redirects only pages:

| What happened | The attribute | The tab |
| --- | --- | --- |
| a sign-out in another tab, `SessionGone(w, false)` | set | stays |
| a sign-in in another tab, also as another account | `changed` where the visitor is named, else removed, as a live shard is kept again | stays; its live parts show the new account, and its acts are refused until it is refreshed (`docs/visitorcheck.md`) |
| the server lost the session: the live connection broke, as in a restart, and it or a shard's own retry meets the guard with no news heard and no reconnect frame still waiting for its open, `SessionGone(w, true)` | set | fetches itself and goes to the login, once |
| the session expired, noticed as a hidden tab is shown and connects again, or by a poll (`ui.Every`), with no news heard and no reconnect frame, `SessionGone(w, true)` | set | the same |
| the session expired, noticed as the server renews the connection (every 10 to 11 minutes), `SessionGone(w, true)` | set | stays until the visitor acts and something asks again |
| any of these but the sign-in, `SessionGone(w, false)` | set | stays |
| the same, no call | none | stays; the live connection is `refused`, a part that asked shows `status 401` in `Failed()` |
| a restart with a new build | none | loads again, into the guard (`docs/shards.md`) |

**A guard that redirects those requests too** takes a tab along with either call
or none, as in `docs/sessions.md`, What navigates a tab nobody touched, and to
the login without the page's address:

- a polled shard, at its next poll, also after a sign-out in another tab;
- a live shard after a lost connection: when the first attempt to connect again
  fails, the shard asks on its own and retries for about three seconds, so it
  may meet the guard first. That holds after a sign-out too, on a page that
  still has a connection, for a public live shard, or had none while the
  visitor signed out.

Behind single sign-on either signs the person in again. The 401 prevents both.
Where the visitor acts, a link leads to the login by the guard's redirect. A
procedure gets the 401: its `Failed()` is set, and the page is marked, or fetches
itself when the session was lost; show a link to the login by the attribute.
What is not live keeps the old account's content until a page is shown: show the
account's name in a live shard, as `examples/own_session` does.
