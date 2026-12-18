// Package ownedup is a route tree for the tests of Client.PastGuards on
// the hooks of direct uploads: its root's middleware refuses every visitor
// but its member, and each hook of its form checks again, inside the hook,
// that the viewer owns what the tree serves. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/ownedup
package ownedup

import (
	"context"
	"net/http"
	"strconv"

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

// Owns reports whether the viewer of ctx owns what the tree serves.
func Owns(ctx context.Context) bool {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name == Owner
}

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

// StoreURL is the address of the test's store, without a slash at the end;
// a part of the upload of NAME goes to StoreURL/NAME/N.
var StoreURL string

// Seen is what the hooks and the function of Upload saw.
var Seen struct {
	// Begun, Signed and Completed are the refs the hooks served the owner.
	Begun, Signed, Completed []string
	// Aborted holds the refs Abort ran for, each with whether its viewer
	// was the owner.
	Aborted map[string]bool
	// Got is the ref of the file the function received, "" for none.
	Got string
}

// Reset clears Seen and sets the store's address.
func Reset(storeURL string) {
	StoreURL = storeURL
	Seen.Begun, Seen.Signed, Seen.Completed, Seen.Aborted, Seen.Got = nil, nil, nil, map[string]bool{}, ""
}

// partURL returns the URL of part n of the upload of name.
func partURL(name string, n int) string { return StoreURL + "/" + name + "/" + strconv.Itoa(n) }

// UploadInput is what the form Upload sends.
type UploadInput struct{ Cover ui.StoredFile }

// Upload stores the owner's file in parts of 4 bytes: the first URL from
// Begin, the others from Sign. Every hook and the function answer 404 for
// any other viewer.
var Upload = ui.NewForm("ownedup.upload", save, ui.Direct(ui.DirectUpload{
	Begin: func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) {
		if !Owns(cx) {
			cx.Fail(http.StatusNotFound)
			return ui.Parts{}, nil
		}
		Seen.Begun = append(Seen.Begun, "up-"+f.Name)
		return ui.Parts{Ref: "up-" + f.Name, Size: 4, URLs: []string{partURL(f.Name, 1)}, Collect: "ETag"}, nil
	},
	Sign: func(cx *ui.Cx, ref string, parts []int) ([]string, error) {
		if !Owns(cx) {
			cx.Fail(http.StatusNotFound)
			return nil, nil
		}
		Seen.Signed = append(Seen.Signed, ref)
		var urls []string
		for _, n := range parts {
			urls = append(urls, partURL(ref[len("up-"):], n))
		}
		return urls, nil
	},
	Complete: func(cx *ui.Cx, ref string, tags []string) error {
		if !Owns(cx) {
			cx.Fail(http.StatusNotFound)
			return nil
		}
		Seen.Completed = append(Seen.Completed, ref)
		return nil
	},
	Abort: func(cx *ui.Cx, ref string) { Seen.Aborted[ref] = Owns(cx) },
}))

func save(cx *ui.Cx, in UploadInput) error {
	if !Owns(cx) {
		cx.Fail(http.StatusNotFound)
		return nil
	}
	Seen.Got = in.Cover.Ref
	cx.Stay()
	return nil
}
