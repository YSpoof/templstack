package view

import (
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
)

// Photo and Doc are the inputs of two forms with a file field, for a
// generic upload widget: Photos uploads through the application, Docs
// straight to storage.
type Photo struct {
	Caption string
	Image   *multipart.FileHeader
}

type Doc struct {
	Title string
	Body  ui.StoredFile
}

var Photos = ui.NewForm("blocks.photo", func(cx *ui.Cx, in Photo) error { return nil })

var Docs = ui.NewForm("blocks.doc", func(cx *ui.Cx, in Doc) error { return nil }, ui.Direct(ui.DirectUpload{
	Begin:    func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) { return ui.Parts{Ref: f.Name}, nil },
	Complete: func(cx *ui.Cx, ref string, tags []string) error { return nil },
	Abort:    func(cx *ui.Cx, ref string) {},
}))
