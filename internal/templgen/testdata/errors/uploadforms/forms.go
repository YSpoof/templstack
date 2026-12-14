// Package uploadforms misspells a file field.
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

var upload = ui.NewForm("templgenTest.badUpload", func(cx *ui.Cx, in Upload) error { return nil }, ui.UploadLimit(64<<20))
