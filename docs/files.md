# Files: the application's scripts, stylesheets and media

`ui.Files` serves an application's own public files (modules, CSS, images,
fonts, audio) under a path of its choice, with one content hash in their
addresses: cached for a year, new addresses after a deploy (`examples/files`).

## Setup

Keep the files in a package of their own: route packages cannot import the
root package (`docs/routing.md`), and every page needs the set.

```go
//go:embed static
var embedded embed.FS

var Static = ui.Files("/static/", must(fs.Sub(embedded, "static")))
```

Mount the set at its own path on an outer mux, beside the generated handler,
not through `http.StripPrefix`: the set reads the whole path. `ui.Hosts` and
`ui.Rules` go around the mux, so they cover the set (`docs/routing.md`, `docs/rules.md`).

```go
mux := http.NewServeMux()
mux.Handle("/static/", assets.Static)
mux.Handle("/", Handler())
```

Write the addresses with `URL`, a slash-separated name inside the set:

```templ
<link rel="stylesheet" href={ assets.Static.URL("app.css") }/>
@ui.Script(assets.Static.URL("app.js"))
```

`ui.Script` writes `<script type="module" src="...">`, with the render's
nonce when there is one, and fails the render for a `src` that is not a
path of the site (a script of another origin needs an integrity value,
which `ui.Script` does not write). templ writes the `string` of `href` as it is (an address
starting with `/` passes its URL check). The path is `/x/` or `/x/y/`,
canonical, without
percent-escapes, outside `/_templstack/`, or `ui.Files` panics. `fsys` is
any `fs.FS` whose files seek: `embed.FS` and `os.DirFS` files do.
`os.DirFS` follows symbolic links; `os.OpenRoot(dir)` then `.FS()` refuses
links that leave the directory.

A module script beside the runtime runs before the runtime has bound the
page's handlers, so an event it dispatches while it loads reaches no
`on.Event` handler. Start it once the page reacts to input: the runtime then
sets `data-templstack="ready"` on the `html` element and dispatches
`templstack:ready` on `document`, once per document load (a navigation in
place keeps the attribute and fires no second event):

```js
const start = () => { /* listen, dispatch */ };
if (document.documentElement.dataset.templstack === "ready") start();
else document.addEventListener("templstack:ready", start, { once: true });
```

## Addresses and answers

`URL("app.js")` is `/static/HASH/app.js`: HASH is 24 hexadecimal digits named
by the content of the whole set (a SHA-256 over every file's name and
content). One hash per set, as a directory, so `import "./util.js"` in a
module and `url(logo.png)` in a stylesheet resolve to files of the same
version without rewriting any file. The plain address is served too.

Only the HASH in the path makes an address immutable. A query is never read:
`/static/app.css?v=3` is the plain address, `no-cache`, revalidated on
every use (one request, then 304), never cached for a year, since a stale or
mistyped `?v=` would pin an old file in browsers for a year. An
application's own `?v=` scheme gets immutable addresses by writing them with
`URL` instead, which every place that needs an address can reach: a
template or Go code (`assets.Static.URL("app.css")`), a block or a view
(below), a service worker's list (`PublicFiles`, below), and the files of
the set themselves, whose relative references (`url(img/logo.png)` in a
stylesheet, `import "./util.js"`, a manifest's `"src": "icon.png"`) resolve
inside the same HASH directory.

Each address has one spelling, the one browsers give a relative reference:
ASCII letters, digits and `-._~!$&'()*+,;=:@[]` as they are, every other
byte percent-escaped in upper case. `image (1).png` is `image%20(1).png`,
`x[1].js` is `x[1].js`, `é.css` is `%C3%A9.css`, so `URL`, an import and
`url("image (1).png")` reach one address. A name holding `%`, `\`, `^`,
`` ` ``, `{`, `|`, `}` or a control character, whose spelling browsers do
not agree on, is never served, and `URL` panics on it.

| Request | Answer |
| --- | --- |
| `/static/HASH/name`, the current HASH | 200, `Cache-Control: public, max-age=31536000, immutable` |
| `/static/name` | 200, `Cache-Control: no-cache`; 304 when unchanged |
| `/static/H/name`, H another 24 hex digits | 404, `Cache-Control: no-store` |
| a missing file, a directory, another letter case, a segment starting with `.` | 404, `no-store` |
| another spelling (`%2F`, `%28`, `%61`, lowercase escapes, raw bytes, `//`) | 404, `no-store` |
| a path outside the set's path | 404, `no-store` |
| a method other than GET and HEAD | 405, `Allow: GET, HEAD` |
| any request to a set whose hash pass failed | 500, `no-store` |
| an `If-Match` of another ETag, a `Range` past the end | 412, 416, `no-store` |

Every answer carries `X-Content-Type-Options: nosniff`; a 200 an `ETag` and
no `Last-Modified`. `Content-Type` comes from a fixed table of extensions
(js, mjs, css, json, map, webmanifest, svg, txt, md, csv, xml, wasm, png,
jpg, jpeg, gif, webp, avif, ico, woff, woff2, ttf, otf, mp3, ogg, wav, mp4,
webm, pdf, ics, yaml, flac, m4a, yml, vtt, opus, aac, mov, zip), the same
on every host, never the host's `/etc/mime.types`; any other, and a name without extension, is `application/octet-stream`. `.html`
and `.htm` go as `text/plain`. A set is for files the application ships,
never for uploads.

Files a browser can open as a document: an `.svg` (`image/svg+xml`) or
`.xml` (`application/xml`) file opened by a link, a navigation, an
`iframe`, an `object` or an `embed` is a document of the site, and its
script would run with the site's origin. Every answer for one (GET, HEAD,
304, ranges, gzip or not, either address) carries
`Content-Security-Policy: script-src 'none'`: no script, event handler or
`javascript:` address runs there, a guard for third-party icons and
vendored files nobody audited. The header is added beside a policy the
application already set on the answer; browsers enforce both. It is not
`sandbox`, which a browser may apply to the document a `<use>` reference
loads and so refuse the sprite. Images, CSS `url(...)` and `<use href>`
sprites are unaffected (verified by `TestFilesNoScriptInTheBrowser`,
`examples/files/filesbox_e2e_test.go`). There is no opt-out: an SVG that
needs its script is a page or an endpoint, not a file of a set.

Text types (scripts, stylesheets, JSON, SVG, text, Markdown, CSV, XML,
WebAssembly) up to 4 MiB are kept in memory and go gzip-compressed when
accepted (`Vary: Accept-Encoding`, the ETag of the bytes sent). Larger text
files and all other files are streamed from `fsys` on every request, with
ranges, never compressed: megabytes of audio are never held in memory.

`URL` of a name that is no file of the set panics with the set's path and
the name: in a page's render the page fails with 500 and the error page,
the panic in the log, and no broken address is written. The files are read
once, at the first `URL` or request, each hashed in one streamed pass. When
that fails (a file it cannot read or that does not seek, a first-level
entry named by 24 lowercase hexadecimal digits, which would read as a
hash), `URL` panics with the error and every request answers 500, the error
logged once: call `URL` once at start, or the first request finds a broken
set. Outside development mode `fsys` must not change while the program
runs: the hash and the ETags would describe other bytes.

## One hash per set, and deploys

An edit of any file changes every address of the set: after a deploy that
changed one script, browsers download every image of the set again. Keep
files that change at other paces in a set of their own (`/media/`).

After a deploy the old HASH answers 404: a page of the old version that
loads a file late (a module imported on demand) gets 404, and so does one
that asks the other version during a rolling update: route a client to one
version for the update (sticky sessions), or let old pages reload.

Script sources and stylesheet links in the head count toward the head digest
(`docs/navigation.md`): put the set's scripts and stylesheets there, and
after a deploy that changed the set the next navigation in place from an old
page is a document load, which runs the new scripts. A link to a file of the
set (`<a href={ ...URL("guide.pdf") }>`) loads as a document: the runtime
follows in place only paths its page list covers. Under a catch-all page
`/{...}` it fetches the file first (also ahead, under
`data-templstack-preload`), sees no page, and loads it as a document, so the
file is requested twice: put `data-templstack-reload` on such a link.

## Files in blocks and views

`SET.URL(NAME)` renders in the browser too, in a block, a page's view and a
component they call, when SET is a package-level `*ui.FileSet` variable (of
the template's package or another) and NAME a constant string:

	<img src={ assets.Static.URL("logo.png") } alt=""/>

The address names the content of the whole set, which the server reads at
run time, so the browser cannot compute it: the generated code registers
each file its browser code names (from an init of the template's file, as
`templstackui.RegisterFile`), and the server writes the address of each
file into the module that holds the code that names it: `exprs.js`, the
code module of a package behind middleware that guards code (served through
that middleware only), or the page's view. A module never lists a file its
code does not name, so the set's other names are not published. The
registration calls `URL` at start-up: a file the set does not have panics
there, naming the template's position, where it used to fail the page's
render with 500. So does a set whose variable is still nil when that init
runs (one created in `main`, or in an `init` function that runs after it):
create it where its variable is declared, `var Static = ui.Files(...)`, or
return the URL from a resource. Code that names a file no file set registered
(generated against another program, or a package not generated in the same
run) fails at start-up too: `ui.Assets()`, which a tree's `Handler()` builds,
panics, `ui: the view of page P names the file ID, which no package
registered: generate every package in one run (templstack generate ./...)`.

A name that is not a constant stops the block or the view (the set of a
set's names is never sent to the browser, which would publish the
directory's listing):

	assets.Static.URL(post.Image): the file's name is not a constant: return the URL from the resource (Static.URL(name) in the resource's function), or write the constant name

Calling `URL` inside a function the template calls is refused too ("calling
assets.Static.URL inside a called function: write it in the template"), and
so is `URL` on a set that no package-level variable holds.

## Development mode

Under `templstack dev` (`TEMPLSTACK_DEV=1`), `URL` returns the plain address
`/static/app.js` after checking that the file exists; every answer is
`no-cache`, each request reads the file, found as production finds it (the
exact names of its directory's listing, not below a link to a directory); a
hashed address answers 404; a host that is not local gets 403. The first
request that reaches the set outside its path logs one line.

The loop rebuilds on changed `.go`, `.templ`, `.css`, `.js` and `.mjs` files
and `go.mod` below the directory it runs in: a set over `embed.FS` shows an
edited image, font or JSON file after the next rebuild; one over `os.DirFS`
of the source directory shows every edit at once.

## Hosts

A set is an `http.Handler`, mounted by the application itself: any middleware
goes around it. Give the application's own host rule to `ui.HostsFunc`
around the mux, so one check covers the set and the tree, and the tree sees
its host checked (`docs/listeners.md`):

```go
consoleHost := func(host string) bool { return slices.Contains(cfg.ConsoleHosts, host) }

mux := http.NewServeMux()
mux.Handle("/static/", assets.Static)
mux.Handle("/", Handler())
server := &http.Server{Addr: *addr, Handler: ui.HostsFunc(mux, consoleHost)}
```

A rule for the set alone wraps it where it is mounted:
`mux.Handle("/static/", myHostCheck(assets.Static))`. In development mode
the set refuses, by itself, a host that is not local (403, see
`TEMPLSTACK_DEV_HOSTS`), as the tree does: DNS rebinding reaches neither.

## Service worker and Content Security Policy

List a set's addresses in `PublicFiles` (`docs/serviceworker.md`):
`ui.Worker{PublicFiles: []string{assets.Static.URL("icon.svg")}}`, for names
of ASCII letters, digits and `-._~!$&'()*+,;=:@`.

Under `script-src 'self'; style-src 'self'` scripts and stylesheets need
nothing more; with `default-src 'none'` add `img-src 'self'`, `font-src
'self'`, `media-src 'self'` for what the set holds (`docs/security.md`).
Under nonces with `'strict-dynamic'`, which ignores `'self'`, a module's
`script` element needs the render's nonce: `ui.Script` writes it.
Under `require-trusted-types-for 'script'` add `trusted-types templstack`:
the runtime registers the worker through that policy (`docs/security.md`).

## What it is not

- No bundling, no minifying, no rewriting of imports: modules load as written.
- No private files: an endpoint (`//templstack:handler`) serves those.
- No files at fixed names at the site's root: `/robots.txt` is an endpoint
  (`robots.txt.go`), an icon a link, `href={ assets.Static.URL("icon.svg") }`.
