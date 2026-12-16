// Package lan is the root of the tree lan, without middleware, written as
// its generated routes_templstack.go would be.
package lan

import (
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/treetest"
	_ "github.com/yspoof/templstack/ui/internal/treetest/components"
	_ "github.com/yspoof/templstack/ui/internal/treetest/features/share"
	"github.com/yspoof/templstack/ui/internal/treetest/web/admin"
)

// Path is the import path of the root.
const Path = treetest.Path + "/lan"

var templstackTree = gen.Tree(gen.TreeSpec{
	Name: Path, Path: Path, Package: "lan",
	Pages:   []string{"/p/{}", "/t/{}"},
	Imports: []string{treetest.Components, treetest.Share, treetest.Path + "/web/admin"},
})

// Runs counts the runs of the package's functions.
var Runs atomic.Int64

var (
	// Open is a procedure of the tree lan.
	Open = ui.NewProc0("lan.open", func(*ui.Cx) string { Runs.Add(1); return "open" })
	// List is a shard of the tree lan.
	List = ui.NewShard0("lan.list", func() templ.Component { return templ.Raw("list") })
	// Refresh names a shard of lan and one of web.
	Refresh = ui.NewProc0("lan.refresh", func(cx *ui.Cx) string { cx.Refresh(List, admin.Stats); return "" })
	// Flight declares a shard of lan and one of web, and refreshes both.
	Flight = ui.NewProc0("lan.flight", func(cx *ui.Cx) string { cx.Refresh(List, admin.Stats); return "" }, ui.Refreshes(List, admin.Stats))
	// Stay is a form that stays on the page and refreshes a shard of lan
	// and one of web.
	Stay = ui.NewForm("lan.stay", func(cx *ui.Cx, in struct{ X string }) error {
		cx.Refresh(List, admin.Stats)
		cx.Stay()
		return nil
	})
	// Theme sets a cookie.
	Theme = ui.NewProc0("lan.theme", func(cx *ui.Cx) string { ui.SetCookie(cx, "theme", "dark", 0); return "" })
	// Upload stores a photo: it calls Uploaded, which the tests set to
	// invalidate a live shard of another tree.
	Upload = ui.NewProc0("lan.upload", func(*ui.Cx) string { Uploaded(); return "" })
)

// Uploaded is what Upload calls.
var Uploaded = func() {}

func init() { gen.RegisterScript("1a1a", "[[() => 5, []]]") }

// Live writes a marker of the package's expression table.
func Live() templ.Component { return ref.TextRef("1a1a.0", "lan") }

// Views are the components that /t/NAME renders, by NAME; the tests fill
// it.
var Views = map[string]func() templ.Component{}

// Handler serves the pages of the tree and the browser files.
func Handler() http.Handler {
	mux := http.NewServeMux()
	page := func(pattern string, c func(*http.Request) templ.Component) {
		h := gen.Route(c, nil)
		mux.Handle("GET "+pattern, h)
		mux.Handle("POST "+pattern, gen.FormPost(h))
	}
	page("/t/{name}", func(r *http.Request) templ.Component {
		if v := Views[r.PathValue("name")]; v != nil {
			return v()
		}
		return gen.NoPage()
	})
	page("/p/{token}", func(*http.Request) templ.Component { return Live() })
	assets := gen.Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gen.RefuseDevHost(w, r) {
			return
		}
		w, r = gen.Install(w, r)
		r = gen.InTree(r, templstackTree)
		if strings.HasPrefix(r.URL.Path, gen.AssetsPath) {
			assets.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// ServiceWorker returns next with the service worker of the tree.
func ServiceWorker(next http.Handler, w gen.Worker) http.Handler {
	return gen.TreeWorker(templstackTree, next, w)
}
