# A page acts only for the visitor it was rendered for

A browser has one session, and its tabs share it. Sign in as another account or
tenant in one tab, and a page left open in another still shows the first one's
records, with their ids: "save client 5" there would write the second one's
client 5. The origin checks and the cookie do not stop it: the page is of this
site and the cookie is valid.

So every page knows whose it is, and the server refuses what it asks to do once
another visitor is signed in. There is nothing to turn on, and no way to turn it
off: it holds wherever a page names its visitor (Naming the visitor).
`examples/own_session` shows it. [`ui/visitorcheck.go`, `browser/visitor.js`]

## What is checked

A page names its visitor by a tag (`data-templstack-visitor`,
`docs/securitystorage.md`, "Snapshots"). Every request the runtime makes for a
part of the page carries it, in `X-Templstack-Visitor`. The server compares it
with the visitor of the request after the middleware ran, which may name the
visitor, and before the body is decoded or the function runs.

There are two kinds of tag, told apart by the first digit, and each is compared
only with its own kind:

- a session's (`ui.StartSession`): another visitor's when the middleware left a
  session and the tag is not that one's, nor that of the one the cookie brought
  and the middleware renewed (`ui.RenewSession`);
- a name's (`ui.SnapshotVisitor`): another visitor's when the item's own
  middleware gave a name and it is a different one.

These pass unchecked:

- a request with no visitor: it acts for no one, and the guard's answer stands;
- a page of no visitor (the tag is `""`), such as a login;
- a page a shared cache may keep (the tag is `?`), the same for everyone;
- a request without the header, or with one of another form.

| Request | Of another visitor's page |
| --- | --- |
| a procedure call | refused |
| a form in place | refused |
| an upload hook: `begin`, `sign`, `complete` | refused |
| the upload hook `abort` | runs: it only frees what the page itself began |
| a stream without `ui.Restart` | refused |
| a stream with `ui.Restart` | served and marked |
| a shard, a resource | served and marked |
| the live connection, a change of its names | served and marked |
| a navigation, a page fetched ahead | served: the new page replaces the old one |
| a form the browser posts itself, an endpoint, a plain handler | not checked |

### Acts are refused

The answer is 412 with the body `412 precondition failed: the page is of another
visitor; reload it`, `X-Templstack-Session: changed` and
`Cache-Control: no-store`. The function does not run. The middleware did, as for
any refused body, and the cookies it set are sent. It is not the 412 of a page
of another build (`docs/deploying.md`): that one names a build and reloads the
page, this one does neither.

A stream that was already open goes on with the session it started with.

### Reads are served and marked

The answer is the normal one plus `X-Templstack-Session: changed`. It is made
with the rights of whoever is signed in now, so it shows nobody anything they
may not read. Refusing it would end the live parts of every other tab each time
the same person signs in again.

So a function that is read must not write: a stream with `ui.Restart` that
writes by the ids of its arguments writes for the new visitor.

## What the page shows

The runtime sets `data-templstack-session="changed"` on the `html` element. A
page with a live or polled part learns of the change by itself, one without at
the visitor's next act. Show a text and a way out:

```css
.changed { display: none; }
html[data-templstack-session="changed"] .changed { display: block; }
```

```templ
<p class="changed">
	Someone signed in anew in this browser: this page saves nothing more.
	<button { on.Click(func() { ui.RefreshPage() })... }>Show the page again</button>
</p>
```

A refused act fails as any other: its `Failed()` is `visitor changed`, and
`templstack:error` and `on.Failure` carry that reason with the status 412.

The runtime never reloads, refreshes or navigates for it. Only the visitor can
say what to do with what they typed: it stays on the screen until they press the
button, so they can copy it first. The refresh carries nothing typed into the
page of another visitor (`docs/refresh.md`).

The attribute is the one a guard sets with `ui.SessionGone`, with another value
(`docs/ownsessions.md`). Of `gone` and `changed` the last word counts, and in
one answer the guard's stands. `changed` goes when a page is shown, by a
navigation, a refresh or from the back-forward cache, and when the page takes a
new tag (below). A live shard kept again does not remove it.

### A page that got another visitor's content is locked

A read answered with `changed` puts the new visitor's content into the old page.
So does the first server event or stream value over a live connection whose
answer was marked. From then on the page is two visitors', and it is locked:

- It sends no act at all. Calls, forms, upload hooks but `abort` and streams
  without `ui.Restart` fail as `visitor changed`, status 412, without a request:
  so does every request of the runtime for a part that is not known as a read.
- It takes no new tag and keeps the mark, also from the back-forward cache.
- Reads and restarting streams go on.
- The next navigation or refresh replaces it whole, layouts and kept elements
  too, and the new page acts again. Nothing else unlocks it.

The cost: if the new visitor then signs out in another tab, a sign-in form on
the locked page needs a refresh first. A page of no one is never locked.

## Changes in place

A request of the page can change the session and leave the page on the screen.
The answer then tells the page a new tag in two cases only:

- **Someone signs in on a page of no one**: a login form that stays (`cx.Stay`),
  or a procedure. The page is theirs from then on.
- **The application renews the session** with `ui.RenewSession`: its word that
  the person is the same. It may be called in a function or in a middleware,
  also on a page fetched ahead or a navigation that is not shown.

```go
old := ui.Session(ctx)
if data, ok := store.Get(old); ok && data.Renew() {
	store.Put(ui.RenewSession(ctx, 12*time.Hour), data) // a new id, the same person
	store.Expire(old, time.Minute)
}
```

Copy the data to the new id and let the old one live a little longer: requests
already sent still carry the old cookie. With no session to renew, when
`ui.Session` gives `""`, `ui.RenewSession` panics. Over a session that `ui.StartSession` started in the same
request it is a sign-in, not a renewal.

Everything else may be another person, and the page is told nothing:

| The request of the page | Its page |
| --- | --- |
| `ui.StartSession` over a session, in a function | the function ran; the next act is refused, reads are marked |
| `ui.StartSession` over a session, in a middleware | this act is refused already, before its function |
| another name of `ui.SnapshotVisitor` over a name | as for `ui.StartSession` |
| a sign-out that stays | keeps its tag: its acts are refused once the next account signs in, also on this page |

That lasts until the page is refreshed or left. The application must do two things:

- **A function that signs in another person, or switches the tenant, must end
  with `cx.Redirect` or `cx.RefreshPage`.** The new page brings its own tag. With
  a `ui.SnapshotVisitor` name, what the function's own answer shows would else be
  in the old page before any marked read locks it.
- **A guard that calls `ui.SessionGone` must refuse the request.** One that says
  `gone` and hands a read on hides the mark, and the page is not locked.

Also:

- **Renew with `ui.RenewSession`, never with `ui.StartSession`.** A middleware
  with a sliding expiry that starts a session instead has every act it does so
  on refused.
- **A middleware that finds another person than the session's must not renew.**
  An identity proxy may change who it names between two requests: compare it with
  the session's. Start a session for the new person, and the old pages are refused,
  which is right; or end the session and answer the request yourself, as a
  request with no visitor passes the check.
- A guard that finds the session unknown calls `ui.EndSession`. A login page
  rendered with a dead session's cookie is else that session's page, and a
  sign-in that stays on it counts as another person's.
- With a cookie of the application's own, a function that signs in and stays calls
  `ui.SnapshotVisitor(cx, name)`. Else the page goes on naming no one, unchecked.

A locked page takes no new tag, nor does one whose own request changed the
session undeclared, until a page is shown that takes over nothing of it (an
entered value, a kept element or attribute). Two renewals in flight at once work:
the last answer to arrive counts. The price: a read sent between the moment a
renewal's cookie is stored and the moment its answer is read is marked, and may
lock the page of the same person until it is refreshed.

The tag the page sends says whose the page is now, and decides more than its
requests: what a refresh keeps (`docs/refresh.md`), under whom a snapshot is
stored, and whether layouts and kept elements stay for the next page: only for
the same person's. After a sign-in that stayed, the next page is shown whole
once, as the layouts are still those of no one; a refresh keeps what was typed.

## Naming the visitor

With `ui.StartSession` the session names the visitor, and there is nothing to
do. Call `ui.SnapshotVisitor` in the tree's root middleware when the session's id
is not the right name:

- **The application has a session cookie of its own.** Without the call no page
  has a tag and nothing is checked (`docs/ownsessions.md`).
- **Sessions are renewed.** `ui.RenewSession` tells only the page that asked: the
  acts of the other open tabs are refused until they are refreshed, though the
  person is the same. And one name is never told in place of another, so a name
  that is the session's id has the page that asked refused too. Name the visitor
  by a value that survives the renewal: a random one made at sign-in, kept in the
  session's row and copied to the new row.
- **One session can switch tenant.** The name includes the tenant. Without a name,
  switch with `ui.StartSession`: the tag does not change with the row alone.

```go
//templstack:middleware publiccode
func Visitor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := ""
		if s, ok := sessions.Of(r); ok {
			// s.Visitor: rand.Text() at sign-in, copied at each renewal
			name = s.Visitor + "/" + s.Tenant
		}
		ui.SnapshotVisitor(r.Context(), name)
		next.ServeHTTP(w, r)
	})
}
```

- The name must not be guessable, as its digest is in the page: never a user id,
  an email or a tenant alone (`docs/securitystorage.md`, "Snapshots").
- It changes at every sign-in, also of the same account.
- **Give one same name on every chain.** An item whose middleware gives no name
  is not checked, such as a procedure of a package outside the route tree.
  Development mode reports each such item once, when a page with a name asks for
  it. An item whose middleware gives another name for the same visitor is always
  refused.
- Give a name that is not empty wherever someone is signed in. `""` says that
  nobody is: the item is not checked, and development mode does not report it.
- So take the tenant from the session's row or the host, never from the page's
  path: a procedure's request has a path of its own.
- The name also decides what stays on screen and what is restored
  (`docs/layouts.md`, `docs/securitystorage.md`).

## The limits

- It is no authorization. Guards and the check of each record in a function still
  decide; a forged or a missing tag passes. It guards visitors against their own
  old page.
- An application that calls `ui.RenewSession` for a different person or tenant
  defeats it: the old page takes the new tag, and its acts run.
- A form the browser posts itself (no JavaScript, before the runtime started, a
  button with `formmethod`) carries no tag. Where that matters, put a value of
  the session in a hidden field and compare it in the function.
- A page of no visitor acts for whoever is signed in now.
- An endpoint, a plain handler and a `fetch` of the application's own script are
  not checked.
- A renewal on a redirect the browser follows by itself is not told to the page,
  whose next act is refused: the redirect to the other form of a page's address
  (`docs/routing.md`, "Trailing slash"), or one of a handler outside the tree.
- The clients of `ui/uitest` send no tag: a test sets the header by hand
  (`docs/testing.md`, "Any other request").
