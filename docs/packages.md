# Packages

For someone who has read `docs/templates.md`. The API lines of the packages an
application imports, `ui`, `rx`, `on` and the others, and of the test package
`ui/uitest`: this page lists what each exports for authors, one line each, with
the guide that explains it.

`@ui.Scripts()` writes, before the framework's script element, one
`<link rel="modulepreload">` in the runtime directory for each module the
runtime loads at start (its static imports and the navigation module with
its imports; not `dev.js` or the service worker's module), then one for
`exprs.js` and one for `pages.js` under the names the page loads them by,
and after them one for each code module the page uses
(`docs/middlewarecode.md`, Code behind middleware), so the browser asks for all of
them while it reads the page. The
list is read from the modules' import statements. There is one link per module of the
runtime's static graph, about 100 today; each costs every document load about
91 B, 35 B more with a 26-character nonce, far less when the application
compresses its pages; the answer to a navigation in place leaves them out, and
preload links do not count in the head digest. With a
nonce in the render (`templ.WithNonce`), `@ui.Scripts()` writes it on the
script element and on each link, so the runtime loads under a nonce-based
content security policy (`docs/security.md`); it does not change the head
digest.

- `github.com/yspoof/templstack/ui`, only what an application writes by hand: `Assets`, `AssetsPath`,
  `Cx`, `Head` (`docs/templates.md`), `Lang(tag)`, the language of the default document, `en-US` by default (`docs/layouts.md`), `NewContext`, `NewProc0` to `NewProc3`, `NewShard0` to `NewShard3`,
  `NewResource0` to `NewResource3` and `Resource0` to `Resource3` (`docs/resources.md`),
  `NotFound`, `Page`, `Proc0` to `Proc3`, `RegisterPages`, `Request`, `Script` (`docs/files.md`), `Scripts`,
  `ServerNavigation(only bool)`, experimental, `true` by default; `false`
  turns on the page data request (`docs/pageviews.md`),
  `ServiceWorker` and `Worker` (`PublicFiles`, `Network`, `Source`;
  `docs/serviceworker.md`; in a program with route trees the tree's
  generated `ServiceWorker` instead),
  `Hosts(next, hosts...)`, the host allowlist of a plain HTTP listener;
  `PlainHTTP(next, hosts...)`, the same for a handler served over plain HTTP
  in production, whose cookies then go without `__Host-` and `Secure`;
  `HostsFunc(next, allow)` and `PlainHTTPFunc(next, allow)`, both with the
  application's rule instead of a list (`docs/listeners.md`,
  `docs/security.md`),
  `Shard0` to `Shard3`, `Styles` (`docs/styles.md`), `TrustOrigin`, `SameOrigin`, `Value`,
  `Wrap` (`docs/templates.md`).
  `Proc0` to `Proc3`, `Shard0` to `Shard3` and `Resource0` to `Resource3` have `Pending` and `Failed`,
  read in reactive expressions (`docs/reactivity.md`, `docs/shards.md`).
  `Shard0` to `Shard3` have `Defer(args..., fallback)`, which places the shard
  and loads it once the page is bound, `Lazy(args..., fallback)`, which loads
  it when its fallback nears the viewport, and `Refresh`, in event handlers and `Effect`
  functions; `Shard` is any of them, and `Refreshable` is
  a `Shard` or a resource, what `Cx.Refresh` and `Refreshes` take in a procedure
  (`docs/shardoptions.md`). `ResourceOption`, made by `Debounce(d)`,
  `Live(...LiveOption)` and `TimeLimit(d)`, is passed after the function to `NewResource0` to
  `NewResource3` (`docs/resources.md`, "Live"). `ShardOption`, an interface made by `Debounce(d)`, `Every(d)`,
  `Live(...LiveOption)` and `TimeLimit(d)` (`docs/timelimits.md`), is passed after the function to `NewShard0` to
  `NewShard3` (`docs/shardoptions.md`); `Reconnect(d) LiveOption`, `d` from 1 s
  to 30 s, bounds the wait of a page after a lost live connection (default
  30 s).
  `Invalidate(it Refreshable)` renders a live shard again, or makes a live
  resource asked for again, on every visible page that shows it, from any
  goroutine, whatever the page's audience (`docs/liveshards.md`,
  `docs/resources.md`). `Audience(fn func(ctx context.Context) string)
  LiveOption` scopes a live shard's or resource's frames: `fn` names whom a
  page belongs to (an account's id), `""` for no one; `InvalidateFor(it
  Refreshable, audience string)` reaches only the pages of that audience
  (`docs/liveshards.md`, "Audiences"). `PollIn(d)` in a
  polled shard's render sets the wait before its next poll (`docs/shardoptions.md`).
  `TrustOrigin(origin string) error` covers procedures, shards and protected
  endpoints: it admits a request whose `Origin` differs from its `Host`. For
  procedures and shards it never admits one the browser marks cross-site; a
  protected endpoint accepts that from a trusted origin.
  `SameOrigin(r *http.Request) bool` reports whether `r` passes that check of
  a protected endpoint, whatever its method: for an endpoint that upgrades a
  `GET` (`docs/endpoints.md`).
  Redirects: `Redirect`, `Moved`, `Cx.Redirect`, `LocalPath` and
  `AllowRedirect(origin string) error` (`docs/serveranswers.md`, `docs/securityanswers.md`).
  `TrustOrigin` and `AllowRedirect` return an error for a malformed origin,
  which then admits nothing: check it, as in
  `if err := ui.AllowRedirect(origin); err != nil { log.Fatal(err) }`.
  `CodeRequest(r *http.Request) bool` reports a request for a code module
  (`GET` or `HEAD` of its address), for a middleware to leave out side
  effects, never to decide access (`docs/middlewarecode.md`, "Code requests in a
  middleware").
  `FormName(r *http.Request) string` returns the form a `POST` addresses
  (its query's `_form`, an upload hook's too), `""` for any other request,
  for a gate that admits a page by path to admit only that page's forms
  (`docs/middlewarecode.md`, "A page a gate lets through").
  `Secret(key []byte) error` sets the program's secret, at least 32 bytes,
  from which the keys of the flash cookie and of direct uploads' references
  are derived (`docs/directuploads.md`), so replicas that share it
  open each other's flashes; a shorter key is an error (`docs/sessions.md`,
  "Several instances").
  Files: `Files(path, fsys) *FileSet`, the application's own public files under
  one content hash, with `FileSet.URL(name)` (`docs/files.md`).
  Text of unknown origin: `ValidText(s string) string`, `s` with U+FFFD for
  what is not valid UTF-8, which no value of a page may hold
  (`docs/values.md`, "Strings").
  Browser navigation: `Go`, `Replace`, `Back`, `BackOr`, `RefreshPage` in event handlers and `Effect` functions, which panic on the server;
  `Cx.RefreshPage` from a procedure or a form's function that stays (`docs/refresh.md`).
  Browser calls: `CopyText` and `CopyTextOf` (the text of a ref's element; awaited, a `bool`), `After`, `AfterKeyed` (one timer per key for the page's handlers), `Vibrate`, `PostToWorker`, `ExitFullscreen` in event handlers, triggers and `Effect` functions, which panic on the server (`docs/browsercalls.md`).
  Procedure options (`ProcOption`) of `NewProc0` to `NewProc3`: `Refreshes`
  (a `RefreshOption`, also a `FormOption`), the shards and resources whose
  new content the answer may carry (`docs/singleflight.md`), and the call policy, `CallPolicy`
  with `Overlap` (default), `Drop`, `Latest`, `Queue` (`docs/server.md`);
  `TimeLimit` (a `LimitOption`, also a `FormOption`, `ResourceOption` and
  `ShardOption`), how long the browser waits for a request's answer, 30 s by
  default, `NoLimit` for no limit (`docs/timelimits.md`).
  Events: `Cx.Emit` (`docs/server.md`). Server events: `Event` (a string
  type), `NewEvent(name string, options ...LiveOption) Event`, with at most
  one `Audience` and one `Reconnect`; `Emit(ev Event, detail string)` to
  every page that listens, `EmitFor(ev Event, audience, detail string)` to
  one audience's pages, from any goroutine, at most once, 256 bytes of text
  (`docs/serverevents.md`).
  Streams: `NewStream0` to `NewStream3`, `Stream0` to `Stream3` (`Each`,
  `Pending`, `Failed`), `StreamOption`, `StreamLimits` (`docs/server.md`);
  `NoLimit` (a `StreamLimits` field's value, or `TimeLimit`'s) and `Restart` (an option), for
  streams that stay open (`docs/streams.md`).
  Failures with a status from 400 to 599: `Fail`, `Cx.Fail` (`docs/serveranswers.md`,
  `docs/errorpage.md`); `ErrorPage(w, r, status)`, a middleware's answer with
  its directory's error page (`docs/middleware.md`).
  Cookies and sessions: `Cookie`, `SetCookie`, `StartSession`,
  `RenewSession` (for the same person), `Session`, `EndSession`, on the `ctx` of a component or a `*ui.Cx`, which is a
  `context.Context` (`docs/sessions.md`); `EndSessions(ids...)`, for sessions
  ended from another request (`docs/securityanswers.md`); `SnapshotVisitor`, the visitor
  snapshots belong to under a session cookie of the application's own
  (`docs/security.md`); it also names the visitor for layouts that stay and
  for live values, so the name must differ per visitor and change at every
  sign-in and sign-out (`docs/layouts.md`), and by it an old page of another
  visitor is refused (`docs/visitorcheck.md`); for such a cookie
  `SessionChanged(w, r)`, `Cx.SessionChanged` and the component
  `SessionNewsScript`, which tell the browser's other tabs of a change, and
  `SessionGone(w, refresh)`, a guard's word to the open page
  (`docs/ownsessions.md`).
  Forms: `NewForm` with `FormOption` and its values `Refreshes`
  (`docs/singleflight.md`), `TimeLimit` (`docs/timelimits.md`), `UploadLimit`,
  `Sensitive` (fields never given back, `docs/forms.md`) and
  `Direct` (`DirectUpload` with `Begin`, `Sign`, `Complete`, `Abort`,
  `HookLimit`;
  `FileInfo`, `Parts`; a stored file field is a `StoredFile` or a slice of
  them: `docs/directuploads.md`), `Form`
  (`Attrs`, `Error`, `Values`, `Field` and `ErrorFor` (a control's name,
  kept value and aria attributes, and its error element's id:
  `docs/formfields.md`), `Name`, `Pending`, `Failed`, `Progress`,
  `Sent`, `Total`, and `Reset` and `Cancel` in event handlers), `Invalid`,
  `Again`, `FormRows`, `Cx.Stay` with `StayOption` and its value `KeepValues`
  (`docs/forms.md`); `ProblemText(fn func(cx *Cx, field string, p Problem)
  string)` words the field errors the framework writes, `Problem` (`NotWholeNumber`,
  `NotNumber`, `NotYesNo`, `UploadNeedsScript`, `UploadExpired`,
  `UploadFailed`, `UploadTooLarge`, and `FormTooLarge`, the text of a form's
  413, for the field `""`; `String` the English default) (`docs/formfields.md`, "The
  application's words"); a file field is a `*multipart.FileHeader` or a slice of
  them; a slice of structs holds rows, whose fields `Form.Name(rows, i,
  field)` names (`Items.0.Price`), and `Again(in)` shows the form again with
  the input `in` ("Rows"); `Form.At(key)` is the instance of a form placed
  once per row, its state its own, and `Cx.FormKey` the key a submission
  carries ("One form, many instances").
  Flash messages: `Flash`, `Flashed` (`docs/sessions.md`).
  Redirects and headers by path: `Rules`, `Rule` (`docs/rules.md`,
  `docs/securityanswers.md`).
  Failures: `OnError(func(r *http.Request, f Failure))`, the one error hook,
  and `Failure` (`Kind`, `Name`, `Status`, `Err`, `Panic`, `Stack`;
  `docs/serveranswers.md`).
- `github.com/yspoof/templstack/ui/gen`: what generated code imports (`Assets`, `AssetsPath`, `Wrap`,
  `RegisterPages`, `RegisterScript`, `RegisterStyles`, `Route`, `RouteNotFound`,
  `NoPage`, `PageRegion`, `RouteProtect`, `Chain`, `Behind`, `Middleware`, `Install`, `FormPost`;
  `Tree(TreeSpec) *RouteTree`, which registers a route tree and proves at
  start that function names are kept, `InTree`, which marks a request as
  served by the tree's handler, `Attach`, for each `//templstack:attach`
  path, `TreeWorker` and `Worker`, for the root package's `ServiceWorker`;
  `RootPackage` stays for files generated before);
  not for applications.
- `github.com/yspoof/templstack/rx`, imported with a dot: `Append`, `Attr`, `Attrs`, `Bind`
  (`ref.OpenRef` wraps a Go helper's binding of a `<details>`, `docs/bindings.md`),
  `BindGroup`, `BindAt` (a field of a row of a slice signal, by key;
  `ref.BindAtRef` and `ref.BindAtContentRef` for Go helpers, `docs/bindings.md`),
  `BindField` (a field of a struct signal; `ref.BindFieldRef` and
  `ref.BindFieldContentRef` for Go helpers, `docs/bindings.md`),
  `BindOption`, `OptionValue` (an option a component makes for a bound
  select: `value`, and `selected` when the select holds it; `ref.OptionValueRef`
  for Go helpers, `docs/bindings.md`), `Class`, `Computed`, `Debounce`, `Derived`, `DetailOf`, `Dispatch`,
  `Effect`, `ElementByID`, `ElementRef` (`docs/refs.md`), `Event` (`Value`, `Checked`, `Key`, `Detail`, `Open`, `ScrollLeft`, `ScrollTop`, `ScrollWidth`, `ScrollHeight`, `ClientWidth`, `ClientHeight`, `ClientX`, `ClientY`, `PageX`, `PageY`, `PointerType`, `Button`, `Buttons`, `CtrlKey`, `ShiftKey`, `AltKey`, `MetaKey`, `TargetMatches`, `TargetData`, `PreventDefault`), `Format`,
  `If`, `Join` (attributes passed to a component, `docs/templates.md`), `Lazy`,
  `LiveState` (`State` that something on the page keeps current, `docs/layouts.md`),
  `Ref`, `Signal`, `State`, `Style`, `Text`, `With`, `Without`;
  `ScrollOption` with `AlignNearest`, `AlignCenter`, `AlignStart`, `AlignEnd`
  and `Smooth`, the options of `ElementRef.ScrollIntoView` and `ElementRef.ScrollToChild`, `Smooth` instant for a visitor who prefers reduced motion; `ElementRef.ShowPopoverAt(anchor)`, a popover anchored to another ref's element (`docs/refs.md`); `ElementRef.FocusFirst(selector)` and `ElementRef.FocusLast(selector)`, which focus the first or last focusable match of a constant selector inside the ref's element (`docs/refs.md`, "A menu that takes the focus");
  `ConfirmLeave`, the leave guard (`docs/leaving.md`); `Query` and
  `QueryFlag`, URL state (`docs/urlstate.md`); `Snapshot`, state kept with the history entry
  (`docs/reactivity.md`); `LocalStorage` and `SessionStorage`, state kept in the
  browser's storage (`docs/storedstate.md`);
  `Memory`, client-only state a layout and its pages share until the document loads again (`docs/storedstate.md`);
  `Broadcast`, one value for every open tab of the origin, and `Leader`, true in one tab for each name (`docs/storedstate.md`, "State every tab shares", "One tab leads");
  `NewMemoryState`, `NewLocalState`, `NewSessionState` and `NewBroadcastState`, a `StoredHandle` of a storage signal other than `Leader` declared once at package level, whose `Use(ctx)` is the direct call (`docs/storedstate.md`, "State a layout and its pages share");
  `NewQueryState`, `NewQueryFlagState` and `NewSnapshotState`, a `QueryHandle` or a `SnapshotHandle` declared once at package level, through whose `Use(ctx)` a layout and its pages share one key of URL state or of a snapshot (`docs/urlstate.md`, "One key for a layout and its pages");
  `Keep`, an element that keeps the visitor's version, in a shard or in a
  block's rows (`docs/shardstate.md`, `docs/scripts.md` "What a block keeps
  when it renders again", `docs/navigation.md`); `ParseInt` and `ParseDecimal`, which read a decimal
  `int` and a decimal text times 10^places into a `ParsedInt` (`Value`, `OK`)
  (`docs/functions.md`).
  `Signal` has `Get`, `Peek` (the value, not followed: `docs/urlstate.md`),
  `Set` and, in handlers, `SetOptimistic`; `Computed` has `Get` and `Peek`
  (`docs/reactivity.md`).
  A reactive expression may also call `strings.HasPrefix`, `HasSuffix`,
  `Contains`, `Index`, `ReplaceAll`, `Split`, `TrimSpace`, `Join`,
  `ToUpper`, `ToLower`, `strconv.Itoa`, `url.QueryEscape`,
  `url.PathEscape`, `templ.URL`, the functions of its own package and the
  exported functions of the other packages of its module
  (`docs/expressions.md`).
- `github.com/yspoof/templstack/format`, imported by name: `Date(ms, layout,
  offset)` with the layouts `ISODate`, `ISODateTime`, `DMY`, `DMYHM`, `MDY`,
  `HM`, `HMS`, `DateLongPT`, `DateShortPT`, `MonthYearPT`, `WeekdayPT`,
  `DateLongEN`, `DateShortEN`, `MonthYearEN`, `WeekdayEN`; `Number(n, style)`,
  `Decimal(units, places, style)`, `Fixed(f, places, style)` with the styles
  `PT`, `EN`, `Plain`; `Money(cents, currency)` with `BRL`, `USD`;
  `Plural(n, one, other)`; `UpperFirst(s)`. The same text on the server and
  in a reactive expression, `""` outside the domain (`docs/format.md`).
- `github.com/yspoof/templstack/on`, imported by name: `on.Click`, one function per standard event,
  named after it in Go's mixed caps (`DblClick`, `KeyDown`, `FocusIn`);
  `on.Event("my-event", h)` for a custom event, `on.Window(on.Event(ev, h))`
  for a server event `ev` (`docs/serverevents.md`); `on.Window(h)` and
  `on.Document(h)` bind `h` to the window or the document, with the functions
  of their own events (`on.PopState`, `on.HashChange`, `on.Storage`,
  `on.Online`, `on.Offline`, `on.Message`, `on.PageShow`, `on.PageHide`,
  `on.VisibilityChange`, ...; `docs/handlers.md`). Handler options (`docs/handleroptions.md`), of type
  `on.Option`: `on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`,
  `on.Passive`, `on.Outside`, `on.NotEditable`, `on.Debounce(d)`, `on.Throttle(d)`,
  `on.Keys(keys...)`, and `on.BeforeFetch`, of `on.Leave` only; a handler that prevents only sometimes calls
  `e.PreventDefault()` instead of `on.Prevent` (`docs/handleroptions.md`). Triggers (`docs/triggers.md`): `on.Visible`, `on.SizeChange`, `on.Interval`, `on.Leave`, `on.Mount`, `on.Flash`, `on.Failure` (with the values `on.FlashMessage` and `on.RequestFailure`).
- `github.com/yspoof/templstack/rx/debug`: `Signals()`, the list of the page's
  signals in development mode (`docs/dev.md`).
- `github.com/yspoof/templstack/rx/ref`: the forms only generated code uses; a Go helper imports it
  (`docs/templates.md`). `FormRef`, `FormError`, `FormValues` are what a
  form's `Attrs`, `Error` and `Values` become in a template (`docs/forms.md`);
  `FormField` is what `Field` becomes (`docs/formfields.md`); `Consumed(ctx)` is
  the context of a resource read the browser follows (`docs/resources.md`).

## Test helpers

Package `github.com/yspoof/templstack/ui/uitest`, for an application's tests;
`docs/testing.md`.

| Name | Meaning |
| --- | --- |
| `New(t, h) *Client` | a client of the handler `h`: one visitor, requests served in process as HTTPS to `localhost`, redirects not followed |
| `NewPlain(t, h, host) *Client` | a client as `New`, but a browser on the plain HTTP page `http://host`: no TLS, no `Sec-Fetch-*`, a jar that keeps no `Secure` or prefixed cookie; on a local host (`localhost`, a loopback address) it sends `Sec-Fetch-*` and keeps them, as a browser does there |
| `Client.Header` | headers sent with every request, under the helper's own |
| `Client.With(t) *Client` | `c` but for `t`, to which it reports: the same handler and cookies, copies of `Header` and of what is showing: for subtests |
| `Client.Showing(placements...) *Client` | the same visitor, whose next calls and submissions in place carry the placements' requests, as for shards declared with `ui.Refreshes` (`docs/singleflight.md`) |
| `Client.Get(path) *Answer` | a page loaded as a document |
| `Client.Navigate(path) *Answer` | a page fetched by the runtime's navigation in place |
| `Client.NavigateFrom(from, path) *Answer` | the same from the page `from` on screen, whose head digest the request names: a page of another head answers that it loads as a document (`Answer.LoadsDocument`) |
| `Client.Follow(a) *Answer`, `Client.FollowFrom(from, a) *Answer` | the one request that follows the redirecting answer `a`: `Get` of its `Location` for a 301, 302 or 303 (or a 307 or 308 of a GET), `Navigate` (`NavigateFrom` with `from`) for the runtime's redirect answer; fails the test for an answer that is no redirect, another origin, a 307 or 308 of a POST |
| `Client.Call(proc, args...) *Answer` | a call of the declared procedure, the arguments checked as a call site checks them |
| `Client.Stream(stream, args...) *Answer` | a stream, returned once its handler returned |
| `Client.StreamFirst(n, stream, args...) *Answer` | a stream's first n values, its request cancelled after them |
| `Client.Refresh(p, args...) *Answer` | a shard's placement rendered again, with its arguments or new ones; scoped signals sent empty |
| `Client.Resource(resource, args...) *Answer` | one set of the declared resource read through its endpoint; `Value` reads the result, `Status` is the set's status for `[STATUS]` |
| `Client.PageData(path, reads...) *Answer`, `Read(resource, args...)`, `Answer.Item(i)` | the page data request of the page at path with the reads, and its item i, read as `Resource`'s answer (`docs/pageviews.md`) |
| `Client.HasView(pattern) bool` | whether the page of that route pattern (`/posts/{id}`, `/`) has a view, in the tree the client's handler serves it from; a pattern that tree does not have fails the test |
| `Embedded[T](page, resource, args...) (T, bool)` | the result a page or shard answer carries for the resource and arguments, and whether it carries one (only for a read the browser follows) |
| `Client.Submit(page, form, values, options...) *Answer` | a form submitted from `page`, without JavaScript or with `InPlace()` |
| `Client.Do(r) *Answer` | any other request, made to the client's origin (HTTPS to `localhost` for `New`) |
| `Client.Cookie(name)`, `Client.SetCookie(name, value)` | a cookie read as `ui.Cookie` reads it, planted as `ui.SetCookie` writes it; no prefix in either mode |
| `Answer` | `Status`, `Header`, `Body` as the handler wrote them |
| `Answer.Clean()` | `Body` without the framework's markers, attributes, script and stylesheet |
| `Answer.Stable()` | the whole answer as one text (status, sorted escaped headers, body; gzip decoded) with the framework's per-answer values of their exact shape (render token, nonce, session token, flash seal, upload token and expiry) as `⟦KIND⟧` placeholders, for `==` between two answers |
| `Answer.Redirect()` | the `Location` of a 3xx, the destination of the runtime's 204, else `""` |
| `Answer.LoadsDocument()` | whether the answer to `NavigateFrom` or `ViewNavigate` is the runtime's 204 "load the address as a document" (a page of another head): `Get` it next |
| `Answer.Refreshes(item)` | whether the answer asks to render the shard again, or to read the resource again |
| `Answer.RefreshesPage()` | whether the answer asks to refresh the page (`cx.RefreshPage`) |
| `Answer.Emitted() []Event` | the events of `cx.Emit`, in order; `Event` has `Name` and `Detail` |
| `Answer.Shard(shard, n) Placement` | the nth placement of a shard, from 1, nested ones included; `Placement` is what `Refresh` takes |
| `Answer.Rendered(p) *Answer` | the render the answer carries for the placement `p` (`Client.Showing`), as the answer of its own request; nil for none |
| `Answer.FormErrors()` | the field errors of a 422 in place; empty map for none, nil for another answer |
| `Answer.Stayed()` | a stay, and whether it keeps the values |
| `Answer.Flash()` | the flash by a redirect's cookie or an answer's header |
| `Value[R](a) R` | a call's result as an `R`; fails for any other answer |
| `Frames[V](a) ([]V, bool)` | a stream's values and whether it failed (`["fail"]` or `["shutdown"]`) |
| `SubmitOption`: `InPlace()`, `File(field, name, content)`, `FileType(field, name, type, content)` | the runtime's submission; a file, its type from the extension or stated |
| `SubmitOption`: `Direct(field, filename, content)`, `Stored(field, ref, name, typ, size)` | a stored file of a form with `ui.Direct`: uploaded through the hooks to URLs the test serves, or its token sealed (`docs/directuploads.md`) |
| `SubmitOption`: `StoredExpired(field, ref, name, typ, size)`, `StoredAsText(field, text)` | a stored file field's expired token, or its text as without JavaScript: the field errors `ui.UploadExpired` and `ui.UploadNeedsScript` |
| `CapTimeLimits(t, d)` | for the rest of the test every page the process serves tells its runtime to wait at most `d` (1 ms to 2^31-1 ms) for the requests whose lapse the page sees as a `timeout`: a test of a browser reaches one at once; `ui.NoLimit`, a navigation's wait, the page refresh and start-up's code modules are not capped (`docs/testingfeatures.md` "Time limits in tests") |
| `CapTimeLimitsForProcess(d)` | the same cap without a test, for the life of the process (0 lifts it): for a main built behind a build tag of its own that serves the application to a browser driven from outside; `docs/testingfeatures.md` |
| `DeclaredTimeLimits() []TimeLimit` | every procedure, form, resource and shard declared with `ui.TimeLimit`: `Kind`, `Name`, `Limit` (`ui.NoLimit` for no limit), by kind then name |
