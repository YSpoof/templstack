// Package kit holds what the directories of realerrorpage share: their
// layouts, texts and middleware.
package kit

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Text renders s.
func Text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

// Layout renders its children between <name> and </name>.
func Layout(name string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<"+name+">"); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</"+name+">")
		return err
	})
}

// Oops is the error page of the directory name.
func Oops(name string, status int) templ.Component {
	return Text(name + " oops " + strconv.Itoa(status))
}

// Guard is the middleware of the directory name: a request with
// X-Refuse: name gets ui.ErrorPage, of the status X-Status gives, 404
// without.
func Guard(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Refuse") != name {
			next.ServeHTTP(w, r)
			return
		}
		status, _ := strconv.Atoi(cmp.Or(r.Header.Get("X-Status"), "404"))
		ui.ErrorPage(w, r, status)
	})
}
