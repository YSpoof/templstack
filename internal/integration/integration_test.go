package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
)

// The error pages and the pages' own 404 contents, as the tests expect them.
const (
	notFound = `<h1 class="not-found">Page not found</h1>`
	noPost   = `<h3 class="not-found">No such post</h3>`
)

// layout is what every page holds from the root layout.
var layout = []string{
	"<!doctype html>",
	// Navigation links are fetched ahead when the pointer rests on them.
	`<nav data-templstack-preload="hover"><a href="/">Home</a>`,
	`<a href="/todos">Todos</a>`,
	`/runtime.js" data-templstack-token="` + T + `" data-templstack-build="`,
	`<a href="/counter">Counter</a>`,
	`<a href="/posts/missing">A missing page</a>`,
}

// pageRow is a path, the status it answers with and what its page holds
// besides the layout.
type pageRow struct {
	path   string
	status int
	want   []string
}

// checkPages requests each row's path twice and requires its status, its
// content, the root layout, the page's token on every marker, another
// token on the second request with nothing else changed, and the build
// named by the header and the script element alike. It returns the builds
// the pages named.
func checkPages(t *testing.T, server *httptest.Server, rows []pageRow) map[string]bool {
	t.Helper()
	builds := map[string]bool{}
	for _, row := range rows {
		builds[checkBuild(t, server, row.path)] = true
		status, page := request(t, server, http.MethodGet, row.path)
		if status != row.status {
			t.Errorf("%s: status %d, want %d", row.path, status, row.status)
		}
		body := rendertest.MaskTokens(page)
		checkTokens(t, row.path, body)
		if _, again := request(t, server, http.MethodGet, row.path); again == page || rendertest.MaskTokens(again) != body {
			t.Errorf("%s: a second request is not the same page with another token", row.path)
		}
		for _, want := range append(row.want, layout...) {
			if !strings.Contains(body, want) {
				t.Errorf("%s: page does not contain %s", row.path, want)
			}
		}
	}
	return builds
}

func TestRoutes(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	// The pages are inside the root layout: their identities are those of
	// the page region, "0:N".
	first, second := rendertest.Signal("0:0", "i", "3"), rendertest.Signal("0:1", "i", "-2")
	title, body := rendertest.Signal("0:0", "t", ""), rendertest.Signal("0:1", "t", "")

	builds := checkPages(t, server, []pageRow{
		{"/", 200, []string{
			"<h1>templstack example</h1>",
			`at <code>/</code>.`,
			// A link under data-templstack-reload always loads a new document.
			`<p data-templstack-reload><a class="reload" href="/print">`,
		}},
		{"/counter", 200, []string{
			`<section class="card" id="first"><h2>Counter from 3</h2>`,
			// Reactive text, event handler and reactive attribute.
			`<p class="big"><!--ts$ ` + T + ` 5ef1b3fc.0 [` + first.Marker() + `]-->3<!--/ts$ ` + T + `--></p>`,
			`<button class="reset" data-ts-5ef1b3fc.4="` + T + ` e click [` + first.Attr() + `,&#34;3&#34;]" disabled data-ts-5ef1b3fc.5="` + T + ` b disabled [` + first.Attr() + `,&#34;3&#34;]">reset</button>`,
			`<span class="negative" hidden data-ts-5ef1b3fc.7="` + T + ` b hidden [` + first.Attr() + `]">, negative</span>`,
			// The second counter's signal has the next identity.
			`<p class="big"><!--ts$ ` + T + ` 5ef1b3fc.0 [` + second.Marker() + `]-->-2<!--/ts$ ` + T + `--></p>`,
			// Each value once, in the page's signal table.
			rendertest.Table(T, first, second) + `</body>`,
		}},
		{"/posts", 200, []string{`<section class="posts"><h2>Posts</h2>`, `<ul class="post-list" data-templstack-preload="visible">`, `<a href="/posts/2">Signals</a>`}},
		{"/posts/2", 200, []string{`<section class="posts"><h2>Posts</h2>`, `<article class="post" id="post-2"><h3>Signals</h3>`}},
		{"/notes?q=ada", 200, []string{`<nav class="tabs" data-templstack-replace>`, `<form class="search" action="/notes"><input type="search" name="q" placeholder="Search the notes" value="ada"`, `<form class="counted" action="/notes" data-ts-`, `<li>Call Ada</li></ul>`}},
		{"/notes/edit", 200, []string{`<form class="note" data-ts-`, ` g leave [` + title.Attr() + `,` + body.Attr() + `,&#34;Discard your unsaved note?&#34;]"`}},
		{"/todos", 200, []string{`<section class="card" id="todos">`, `<ul class="tasks">`}},
		// Not found, inside the root layout; an unknown post too.
		{"/missing", 404, []string{notFound, `Nothing lives at <code>/missing</code>.`}},
		{"/posts/9", 404, []string{`<section class="posts"><h2>Posts</h2>`, `<p class="no-post">There is no post 9.</p>`}},
		{"/posts/x", 404, []string{noPost}},
		// The navigation's link to a missing page: a path of the page list
		// that the server answers with the nearest error page, that of
		// posts, inside the posts layout.
		{"/posts/missing", 404, []string{`<section class="posts"><h2>Posts</h2><!--ts& ` + T + ` page-->` + noPost, `Nothing lives at <code>/posts/missing</code>.`}},
		{"/posts/02", 404, []string{noPost}},
	})
	if len(builds) != 1 {
		t.Errorf("pages name %d builds, want one: %v", len(builds), builds)
	}
	if status, _ := request(t, server, http.MethodPost, "/counter"); status != http.StatusMethodNotAllowed {
		t.Errorf("POST /counter: status %d, want 405", status)
	}
	if status, _ := request(t, server, http.MethodHead, "/posts/1"); status != http.StatusOK {
		t.Errorf("HEAD /posts/1: status %d, want 200", status)
	}
}

// TestBrowserFiles: the runtime and the handlers of the generated code are
// served; among the handlers, the counter's and the todo list's call of
// its procedure.
func TestBrowserFiles(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()

	for _, name := range []string{"runtime.js", "exprs.js"} {
		if status, _ := request(t, server, http.MethodGet, "/_templstack/"+name); status != http.StatusOK {
			t.Errorf("%s: status %d", name, status)
		}
	}
	_, exprs := request(t, server, http.MethodGet, "/_templstack/exprs.js")
	for _, want := range []string{
		`[(count) => () => { count.set($.add(count.get(), 1n)); }, ["si"]]`,
		`(await addTask.call(title.get()))`,
	} {
		if !strings.Contains(exprs, want) {
			t.Errorf("exprs.js does not hold %s", want)
		}
	}
	// The handler's procedure is named in the page that captures it.
	if _, todos := request(t, server, http.MethodGet, "/todos"); !strings.Contains(todos, "integration.addTask") {
		t.Errorf("/todos does not name integration.addTask")
	}
}

// TestPageList checks the list of pages the browser runtime reads to follow
// links in place: every page of the application, a parameter as {}; the
// error pages left out.
func TestPageList(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()

	status, body := request(t, server, http.MethodGet, "/_templstack/pages.js")
	want := `export default ["/","/account","/account/settings","/admin","/counter","/loading","/loading/slow","/notes","/notes/edit","/posts","/posts/{}","/print","/profile","/search","/searching","/signin","/signup","/staff","/staff/admin","/stream","/styled","/theme","/todos","/upload"];` + "\n"
	if status != http.StatusOK || body != want {
		t.Errorf("pages.js: status %d, body %q, want %q", status, body, want)
	}
}
