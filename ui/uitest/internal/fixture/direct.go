package fixture

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// The forms of direct uploads (ui.Direct), submitted from any page of the
// tree, against the store at StoreURL, which a test serves.

// DirectPost is what the direct forms send.
type DirectPost struct {
	Title string
	Cover ui.StoredFile
	Files []ui.StoredFile
}

// DirectSeen is what the direct forms' hooks and function saw.
var DirectSeen struct {
	// StoreURL is the address of the test's store, without a slash at the
	// end; a part of the upload of NAME goes to StoreURL/NAME/N.
	StoreURL string
	Signed   [][]int
	Tags     [][]string
	Complete []string
	Runs     int
	Got      DirectPost
}

// ResetDirect clears DirectSeen and sets the store's address.
func ResetDirect(storeURL string) {
	DirectSeen.StoreURL = storeURL
	DirectSeen.Signed, DirectSeen.Tags, DirectSeen.Complete, DirectSeen.Runs, DirectSeen.Got = nil, nil, nil, 0, DirectPost{}
}

// partURL returns the URL of part n of the upload of name.
func partURL(name string, n int) string { return fmt.Sprintf("%s/%s/%d", DirectSeen.StoreURL, name, n) }

var directHooks = ui.DirectUpload{
	// Begin presigns parts of 4 bytes, the first URL only, the rest by
	// Sign; a file named refuse.txt is refused.
	Begin: func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) {
		if f.Name == "refuse.txt" {
			return ui.Parts{}, ui.Invalid(f.Field, "must be an image")
		}
		return ui.Parts{Ref: "up-" + f.Name, Size: 4, URLs: []string{partURL(f.Name, 1)}, Collect: "ETag"}, nil
	},
	Sign: func(cx *ui.Cx, ref string, parts []int) ([]string, error) {
		DirectSeen.Signed = append(DirectSeen.Signed, parts)
		var urls []string
		for _, n := range parts {
			urls = append(urls, partURL(strings.TrimPrefix(ref, "up-"), n))
		}
		return urls, nil
	},
	Complete: func(cx *ui.Cx, ref string, tags []string) error {
		DirectSeen.Complete = append(DirectSeen.Complete, ref)
		DirectSeen.Tags = append(DirectSeen.Tags, tags)
		return nil
	},
	Abort: func(*ui.Cx, string) {},
}

func saveDirect(cx *ui.Cx, in DirectPost) error {
	DirectSeen.Runs++
	DirectSeen.Got = in
	return nil
}

var (
	// Direct uploads in parts, with Sign.
	Direct = ui.NewForm("fixture.direct", saveDirect, ui.Direct(directHooks))
	// DirectSingle uploads with one presigned PUT that sends the file's
	// Content-Type, nothing collected.
	DirectSingle = ui.NewForm("fixture.directSingle", saveDirect, ui.Direct(ui.DirectUpload{
		Begin: func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) {
			return ui.Parts{Ref: "one-" + f.Name, URLs: []string{partURL(f.Name, 1)}, Header: http.Header{"Content-Type": {f.Type}}}, nil
		},
		Complete: directHooks.Complete,
		Abort:    directHooks.Abort,
	}))
)
