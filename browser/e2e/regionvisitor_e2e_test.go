//go:build e2e

package e2e_test

import (
	"context"
	"crypto/rand"
	"html"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// regionVisitorWho is a layout's live shard that shows the user the
// application's own session cookie names.
var regionVisitorWho = ui.NewShard0("e2eRegionVisitor.who", func() templ.Component {
	return rawHTML(func(ctx context.Context) string {
		return `<span id="who">` + html.EscapeString(ui.Cookie(ctx, "user")) + `</span>`
	})
}, ui.Live())

// regionVisitorPage is a page of a layout that holds regionVisitorWho,
// around a page region with a link to switch to user as.
func regionVisitorPage(name, as string) templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,"><script>` + recorder + `</script>`
		}),
		ui.Scripts(),
		rawHTML(func(context.Context) string { return `<title>visitor</title></head><body>` }),
		regionVisitorWho.Component(),
		ui.PageRegion(rawHTML(func(context.Context) string {
			return `<main><h1>` + name + `</h1><a id="switch" href="/switch?as=` + as + `">switch</a></main>`
		})),
		rawHTML(func(context.Context) string { return `</body></html>` }),
	)
}

// regionVisitorKey is the script key of the refresh button's expression.
const regionVisitorKey = "e2e5f1c3"

const regionVisitorExpressions = `[[(x) => () => { x.refresh(); }, "h"]]`

// regionVisitorRefreshPage is regionVisitorPage with a button in the
// layout that refreshes regionVisitorWho, as a procedure's cx.Refresh
// does: its content changes, its generation stays.
func regionVisitorRefreshPage(name, as string) templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,"><script>` + recorder + `</script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			refresh := render.From(ctx).Marker(`e click ["e2eRegionVisitor.who"]`)
			return `<title>visitor</title></head><body><button id="refresh" data-ts-` + regionVisitorKey + `.0="` + html.EscapeString(refresh) + `">R</button>`
		}),
		regionVisitorWho.Component(),
		ui.PageRegion(rawHTML(func(context.Context) string {
			return `<main><h1>` + name + `</h1><a id="switch" href="/switch?as=` + as + `">switch</a></main>`
		})),
		rawHTML(func(context.Context) string { return `</body></html>` }),
	)
}

// TestLayoutLiveShardOfAnotherVisitor: an application with a session
// cookie of its own signs out A and in B by redirects in place. Without a
// visitor name, its pages name no visitor, so the frame counts the live
// shard's content, which differs: the body is replaced, and A's content is
// never on screen in B's page. With ui.SnapshotVisitor of the session, the
// visitor's tag differs: the body is replaced too.
func TestLayoutLiveShardOfAnotherVisitor(t *testing.T) {
	for _, named := range []bool{false, true} {
		t.Run(map[bool]string{false: "own cookie", true: "SnapshotVisitor"}[named], func(t *testing.T) {
			mux := http.NewServeMux()
			assets, pages := ui.Assets(), jsScript(`export default ["/home","/switch"];`)
			mux.Handle(ui.AssetsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/pages.js") || pagesName.MatchString(r.URL.Path) { // in the runtime's own directory, under its plain or its content name
					pages(w, r)
					return
				}
				assets.ServeHTTP(w, r)
			}))
			page := func(r *http.Request) {
				if named {
					ui.SnapshotVisitor(r.Context(), ui.Cookie(r.Context(), "sid"))
				}
			}
			mux.Handle("/home", ui.Page(func(r *http.Request) templ.Component {
				page(r)
				return regionVisitorPage("home", "B")
			}))
			mux.Handle("/switch", ui.Page(func(r *http.Request) templ.Component {
				ui.SetCookie(r.Context(), "user", r.URL.Query().Get("as"), time.Hour)
				ui.SetCookie(r.Context(), "sid", rand.Text(), time.Hour) // a new session at each sign-in
				return ui.Redirect("/home")
			}))
			server := loggedServer(t, mux)
			defer server.Close()
			defer server.CloseClientConnections()
			c, stop := openPageFor(t, server.URL+"/switch?as=A", time.Minute)
			defer stop()
			perfOpen(t, c, server.URL+"/home")
			got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
  const $ = (id) => document.getElementById(id);
  await until(() => document.documentElement.getAttribute("data-templstack-live") === "open");
  const before = $("who").textContent;
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve([event.detail.swap, $("who").textContent]), { once: true });
  $("switch").click();
  const [swap, shown] = await promise;
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 300); return promise; })();
  return [before, swap, shown, $("who").textContent, location.pathname, globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
			if want := `"A | body | B | B | /home | "`; got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

// TestLayoutLiveShardRefreshedThenSignedOut: a page that names no visitor
// counts its layout live shard's content in the frame as rendered. Signed
// in without a navigation (a request that sets the cookie, then a refresh
// of the shard, its generation the same), then signed out by a redirect in
// place to a page whose frame is the anonymous one on screen: the region
// alone is replaced, and the shard asks again, so A's name does not stay.
func TestLayoutLiveShardRefreshedThenSignedOut(t *testing.T) {
	gen.RegisterScript(regionVisitorKey, regionVisitorExpressions)
	mux := http.NewServeMux()
	assets, pages := ui.Assets(), jsScript(`export default ["/home","/switch"];`)
	mux.Handle(ui.AssetsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/pages.js") || pagesName.MatchString(r.URL.Path) { // in the runtime's own directory, under its plain or its content name
			pages(w, r)
			return
		}
		assets.ServeHTTP(w, r)
	}))
	mux.Handle("/home", ui.Page(func(r *http.Request) templ.Component { return regionVisitorRefreshPage("home", "") }))
	mux.Handle("/switch", ui.Page(func(r *http.Request) templ.Component {
		ui.SetCookie(r.Context(), "user", r.URL.Query().Get("as"), time.Hour)
		return ui.Redirect("/home")
	}))
	server := loggedServer(t, mux)
	defer server.Close()
	defer server.CloseClientConnections()
	c, stop := openPageFor(t, server.URL+"/home", time.Minute)
	defer stop()
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
  const $ = (id) => document.getElementById(id);
  await until(() => document.documentElement.getAttribute("data-templstack-live") === "open");
  const before = $("who").textContent;
  await fetch("/switch?as=A", { redirect: "manual" });
  $("refresh").click();
  await until(() => $("who").textContent === "A");
  const signedIn = $("who").textContent;
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  $("switch").click();
  const swap = await promise;
  await until(() => $("who").textContent !== "A");
  return [before, signedIn, swap, $("who").textContent, location.pathname, globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
	if want := `" | A | page |  | /home | "`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
