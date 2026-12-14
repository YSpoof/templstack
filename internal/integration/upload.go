package integration

import (
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// UploadInput is what the upload form sends: a title and one file.
type UploadInput struct {
	Title string
	File  *multipart.FileHeader
}

// upload takes one file; nothing is kept. On success the page shows what
// arrived, through its address.
var upload = ui.NewForm("integration.upload", func(cx *ui.Cx, in UploadInput) error {
	if strings.TrimSpace(in.Title) == "" {
		return ui.Invalid("Title", "is required")
	}
	if in.File == nil {
		return ui.Invalid("File", "choose a file")
	}
	cx.Redirect("/upload?got=" + url.QueryEscape(fmt.Sprintf("%s %s %d", in.Title, in.File.Filename, in.File.Size)))
	return nil
})
