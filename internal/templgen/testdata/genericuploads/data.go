// Package genericuploads has a generic upload widget over a form of any
// type, used by two forms of different types, of its own package and of
// another (kit).
package genericuploads

import (
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
)

// Photo and Doc are the inputs of two forms with a file field: photos
// uploads through the application, docs straight to storage.
type Photo struct{ Image *multipart.FileHeader }

type Doc struct {
	Title string
	Body  ui.StoredFile
}

var photos = ui.NewForm("genericuploads.photo", func(cx *ui.Cx, in Photo) error { return nil })

var docs = ui.NewForm("genericuploads.doc", func(cx *ui.Cx, in Doc) error { return nil }, ui.Direct(ui.DirectUpload{
	Begin:    func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) { return ui.Parts{Ref: f.Name}, nil },
	Complete: func(cx *ui.Cx, ref string, tags []string) error { return nil },
	Abort:    func(cx *ui.Cx, ref string) {},
}))
