// Package uploadforms writes a form with file fields.
package uploadforms

import (
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
)

type Upload struct {
	Title  string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
	Album  struct{ Cover *multipart.FileHeader }
}

var upload = ui.NewForm("templgenTest.upload", func(cx *ui.Cx, in Upload) error { return nil }, ui.UploadLimit(64<<20))
