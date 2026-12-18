package leftoutvalues

import (
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
)

// DocIn is the input of a direct-upload form: a text field and a stored
// file field.
type DocIn struct {
	Title string
	Doc   ui.StoredFile
}

// UpIn is the input of a multipart form: a text field and a file field.
type UpIn struct {
	Title  string
	Avatar *multipart.FileHeader
}

var docForm = ui.NewForm("leftoutvalues.doc", func(cx *ui.Cx, in DocIn) error { return ui.Invalid("Title", "no") }, ui.Direct(ui.DirectUpload{
	Begin:    func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) { return ui.Parts{}, nil },
	Sign:     func(cx *ui.Cx, ref string, parts []int) ([]string, error) { return nil, nil },
	Complete: func(cx *ui.Cx, ref string, tags []string) error { return nil },
	Abort:    func(cx *ui.Cx, ref string) {},
}))

var upForm = ui.NewForm("leftoutvalues.up", func(cx *ui.Cx, in UpIn) error { return ui.Invalid("Title", "no") })
