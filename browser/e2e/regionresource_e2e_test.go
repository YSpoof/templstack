//go:build e2e

package e2e_test

import (
	"context"
	"html"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// regionResourceKey is the script key of this test's hand-written table.
const regionResourceKey = "e2e7e501"

const regionResourceExpressions = `[` +
	`[(q, set) => q.get(set), ["q", "t"]],` + // 0: { posts.Get(ctx, set) }
	`[(p) => async () => { await p.call(); }, ["p"]]` + // 1: bump.Call()
	`]`

var (
	// regionResourceVersion is the posts' version, which bump raises.
	regionResourceVersion atomic.Int64
	regionResourcePosts   = ui.NewResource1("e2eRegionResource.posts", func(cx *ui.Cx, set string) (string, error) {
		return "posts " + set + " v" + string(rune('0'+regionResourceVersion.Load())), nil
	})
	_ = ui.NewProc0("e2eRegionResource.bump", func(cx *ui.Cx) bool {
		regionResourceVersion.Add(1)
		cx.Refresh(regionResourcePosts)
		return true
	})
)

// regionResourceText is a followed read of posts at set in the element id,
// as generated code writes a reactive read.
func regionResourceText(id, set string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, `<p id="`+id+`">`)
		if err := ref.TextRef(regionResourceKey+".0", regionResourcePosts.Get(ref.Consumed(ctx), set), regionResourcePosts, set).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</p>`)
		return err
	})
}

// regionResourceLayout reads posts at "layout" and holds a button that
// calls bump, around the page region.
var regionResourceLayout = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	io.WriteString(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,"><title>Resources</title><script src="/e2e/recorder.js"></script>`)
	if err := ui.Scripts().Render(ctx, w); err != nil {
		return err
	}
	io.WriteString(w, `</head><body><nav><a id="one" href="/one">one</a> <a id="two" href="/two">two</a></nav>`)
	if err := regionResourceText("layout", "layout").Render(ctx, w); err != nil {
		return err
	}
	marker := render.From(ctx).Marker(`e click ["e2eRegionResource.bump"]`)
	io.WriteString(w, `<button id="bump" data-ts-`+regionResourceKey+`.1="`+html.EscapeString(marker)+`">bump</button>`)
	if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</body></html>`)
	return err
})

// TestRegionSwapResources: two pages of one layout each read posts at
// their own set, the layout at a third. A navigation between them swaps
// the region alone and asks for nothing: the page carries the new set,
// and the layout keeps its value. Then a procedure that refreshes posts
// costs exactly one resource request, for the sets shown now.
func TestRegionSwapResources(t *testing.T) {
	gen.RegisterScript(regionResourceKey, regionResourceExpressions)
	regionResourceVersion.Store(0)
	var resources atomic.Int64
	mux := http.NewServeMux()
	pages := jsScript(`export default ["/one","/two"];`)
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	page := ui.Page(func(r *http.Request) templ.Component {
		return ui.Wrap(regionResourceLayout, ui.PageRegion(regionResourceText("page", r.PathValue("page"))))
	})
	mux.Handle("/{page}", page)
	server := loggedServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, ui.AssetsPath+"resource/"):
			resources.Add(1)
		case strings.HasPrefix(r.URL.Path, ui.AssetsPath) && (strings.HasSuffix(r.URL.Path, "/pages.js") || pagesName.MatchString(r.URL.Path)):
			pages(w, r) // the runtime's page list, in its own directory, under its plain or its content name
			return
		}
		mux.ServeHTTP(w, r)
	}))
	defer server.Close()
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
  const text = (id) => document.getElementById(id).textContent;
  const before = [text("layout"), text("page")].join(", ");
  const layout = document.getElementById("layout");
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  document.getElementById("two").click();
  const swap = await promise;
  await until(() => text("page") === "posts two v0");
  return [before, swap, text("page"), text("layout"), document.getElementById("layout") === layout].join(" | ");
})()`)
	if want := `"posts layout v0, posts one v0 | page | posts two v0 | posts layout v0 | true"`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	time.Sleep(300 * time.Millisecond)
	if n := resources.Load(); n != 0 {
		t.Errorf("%d resource requests after the swap, want 0", n)
	}
	got = c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
  const text = (id) => document.getElementById(id).textContent;
  document.getElementById("bump").click();
  await until(() => text("layout") === "posts layout v1" && text("page") === "posts two v1");
  return [text("layout"), text("page"), globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
	if want := `"posts layout v1 | posts two v1 | "`; got != want {
		t.Errorf("after bump: got %s, want %s", got, want)
	}
	time.Sleep(300 * time.Millisecond)
	if n := resources.Load(); n != 1 {
		t.Errorf("%d resource requests after the refresh, want 1", n)
	}
}
