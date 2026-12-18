// Package owned is a route tree for the tests of Client.PastGuards: its
// root's middleware refuses every visitor but its member, and each of its
// declarations checks again, inside its function, that the viewer owns
// what it serves. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/owned
package owned

import (
	"context"
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// Owner is the one member, and the owner of everything the tree serves.
const Owner = "ann"

// viewerKey is the context key of the viewer Guard admitted.
type viewerKey struct{}

// WithViewer returns ctx carrying name as the viewer, as Guard puts it.
func WithViewer(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, viewerKey{}, name)
}

// Viewer returns the viewer of ctx, "" for none.
func Viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}

// Owns reports whether the viewer of ctx owns what the tree serves.
func Owns(ctx context.Context) bool { return Viewer(ctx) == Owner }

// Guard refuses, with 401, a visitor whose cookie user is not the member,
// and puts the member in the request's context as the viewer.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := ui.Cookie(r.Context(), "user")
		if name != Owner {
			http.Error(w, "401 unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithViewer(r.Context(), name)))
	})
}

// Note is the owner's note; any other viewer gets 404.
var Note = ui.NewResource0("owned.note", func(cx *ui.Cx) (string, error) {
	if !Owns(cx) {
		cx.Fail(http.StatusNotFound)
		return "", nil
	}
	return "the owner's note", nil
})

// Rename answers the new name for the owner; any other viewer gets 404.
var Rename = ui.NewProc1("owned.rename", func(cx *ui.Cx, name string) string {
	if !Owns(cx) {
		cx.Fail(http.StatusNotFound)
		return ""
	}
	return "renamed " + name
})

// EditInput is what the form Edit sends.
type EditInput struct{ Title string }

// Edit stays for the owner; any other viewer gets 404.
var Edit = ui.NewForm("owned.edit", func(cx *ui.Cx, in EditInput) error {
	if !Owns(cx) {
		cx.Fail(http.StatusNotFound)
		return nil
	}
	cx.Stay()
	return nil
})

// Card is the owner's card, placed on /; any other viewer gets 404.
var Card = ui.NewShard0("owned.card", card)
