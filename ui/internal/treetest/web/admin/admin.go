// Package admin is the directory /admin of the tree web, behind the
// middleware RequireAdmin.
package admin

import (
	"mime/multipart"
	"net/http"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// RequireAdmin lets through requests with X-User: admin; others get 403.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") != "admin" {
			http.Error(w, "admin only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Runs counts the runs of the package's functions.
var Runs atomic.Int64

var (
	// Ban is a procedure of the tree web.
	Ban = ui.NewProc0("admin.ban", func(*ui.Cx) string { Runs.Add(1); return "banned" })
	// Stats is a shard of the tree web.
	Stats = ui.NewShard0("admin.stats", func() templ.Component { Runs.Add(1); return templ.Raw("stats") })
	// Feed is a stream of the tree web.
	Feed = ui.NewStream0("admin.feed", func(cx *ui.Cx, send func(string) error) error { Runs.Add(1); return send("item") })
	// Purge is a form of the tree web.
	Purge = ui.NewForm("admin.purge", func(*ui.Cx, struct{ Why string }) error { Runs.Add(1); return nil })
	// Upload is a form of the tree web that takes a file.
	Upload = ui.NewForm("admin.upload", func(*ui.Cx, struct {
		Name string
		File *multipart.FileHeader
	}) error {
		Runs.Add(1)
		return nil
	})
)

func init() { gen.RegisterScript("adad", "[[() => 4, []]]") }

// Panel writes a marker of the package's expression table.
func Panel() templ.Component { return ref.TextRef("adad.0", "panel") }
