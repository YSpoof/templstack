// Package directforms names the fields of stored files.
package directforms

import "github.com/yspoof/templstack/ui"

type Post struct {
	Title string
	Cover ui.StoredFile
	Files []ui.StoredFile
}

var post = ui.NewForm("templgenTest.direct", func(cx *ui.Cx, in Post) error { return nil }, ui.Direct(ui.DirectUpload{
	Begin:    func(*ui.Cx, ui.FileInfo) (ui.Parts, error) { return ui.Parts{}, nil },
	Complete: func(*ui.Cx, string, []string) error { return nil },
	Abort:    func(*ui.Cx, string) {},
}))
