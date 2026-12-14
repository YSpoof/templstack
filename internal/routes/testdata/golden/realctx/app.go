// Package realctx is generated with the default configuration, for the
// wrapper of docs/routing.md ("Generating, and main.go"): a value an outer
// handler puts in the request's context reaches the page's component, as
// ctx, and the procedure, as cx.Context().
package realctx

import (
	"context"
	"io"
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

type storeKey struct{}

// WithStore hands store to everything next serves.
func WithStore(store string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), storeKey{}, store)))
	})
}

func storeFrom(ctx context.Context) string {
	store, _ := ctx.Value(storeKey{}).(string)
	return store
}

//templstack:page
func Home() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "page store "+storeFrom(ctx))
		return err
	})
}

var _ = ui.NewProc0("realctx.store", func(cx *ui.Cx) string { return "procedure store " + storeFrom(cx.Context()) })
