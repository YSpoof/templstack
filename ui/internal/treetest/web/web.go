// Package web is the root of the tree web, written as its generated
// routes_templstack.go would be: its chains, its tree, the attachments and
// a Handler that marks every request with the tree.
package web

import (
	"net/http"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/treetest"
	_ "github.com/yspoof/templstack/ui/internal/treetest/components"
	_ "github.com/yspoof/templstack/ui/internal/treetest/desktopkit"
	_ "github.com/yspoof/templstack/ui/internal/treetest/features/ban"
	_ "github.com/yspoof/templstack/ui/internal/treetest/features/share"
	"github.com/yspoof/templstack/ui/internal/treetest/web/admin"
)

// Path is the import path of the root.
const Path = treetest.Path + "/web"

var templstackM1 = gen.Chain(nil, Path+"/admin", admin.RequireAdmin)

var templstackTree = gen.Tree(gen.TreeSpec{
	Name: Path, Path: Path, Package: "web",
	Pages:   []string{"/admin", "/admin/t/{}", "/late", "/t/{}"},
	Imports: []string{treetest.Components, treetest.Desktopkit},
})

func init() {
	gen.Attach(templstackTree, nil, treetest.Share)
	gen.Attach(templstackTree, templstackM1, treetest.Ban)
}

// Clock is a shard of the root, which has no middleware.
var Clock = ui.NewShard0("web.clock", func() templ.Component { return templ.Raw("clock") })

// Photos is a live shard of the root: the desktop page's photos.
var Photos = ui.NewShard0("desk.photos", func() templ.Component { return templ.Raw("photos") }, ui.Live())

// Uploaded is a server event of the tree web.
var Uploaded = ui.NewEvent("desk:uploaded")

// Via calls f, with code of web on the stack: f runs as web's caller and
// web's code at once.
//
//go:noinline
func Via(f func()) { f() }

// Notice is a form that sets a flash.
var Notice = ui.NewForm("web.notice", func(cx *ui.Cx, in struct{ X string }) error {
	ui.Flash(cx, "notice", "Saved.")
	return nil
})

// Views are the components that /t/NAME and /admin/t/NAME render, by
// NAME; the tests fill it.
var Views = map[string]func() templ.Component{}

func view(r *http.Request) templ.Component {
	if v := Views[r.PathValue("name")]; v != nil {
		return v()
	}
	return gen.NoPage()
}

// late creates the procedure late.ping while rendering, as code of the
// tree that runs in a request.
var late sync.Once

// Handler serves the pages of the tree and the browser files.
func Handler() http.Handler {
	mux := http.NewServeMux()
	page := func(pattern string, m *gen.Middleware, c func(*http.Request) templ.Component) {
		h := gen.Behind(m, gen.Route(c, nil))
		mux.Handle("GET "+pattern, h)
		mux.Handle("POST "+pattern, gen.FormPost(h))
	}
	page("/t/{name}", nil, view)
	page("/admin/t/{name}", templstackM1, view)
	page("/late", nil, func(*http.Request) templ.Component {
		late.Do(func() { ui.NewProc0("late.ping", func(*ui.Cx) string { return "late" }) })
		return templ.Raw("late")
	})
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
