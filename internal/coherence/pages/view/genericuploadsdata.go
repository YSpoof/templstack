package view

import "github.com/yspoof/templstack/ui"

// Photo and Doc are the inputs of two forms with a file field, for a
// generic upload widget; both upload straight to storage, so the suite's
// URL-encoded submissions reach them. Both always fail, with an error on
// their text field whose text needs escaping.
type Photo struct {
	Caption string
	Image   ui.StoredFile
}

type Doc struct {
	Title string
	Body  ui.StoredFile
}

var Photos = ui.NewForm("pages.photo", func(cx *ui.Cx, in Photo) error {
	return ui.Invalid("Caption", `<too long> & "odd"`)
}, ui.Direct(direct))

var Docs = ui.NewForm("pages.doc", func(cx *ui.Cx, in Doc) error {
	return ui.Invalid("Title", `<taken> & "gone"`)
}, ui.Direct(direct))

// direct is the hooks of both forms, never called.
var direct = ui.DirectUpload{
	Begin:    func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) { return ui.Parts{Ref: f.Name}, nil },
	Complete: func(cx *ui.Cx, ref string, tags []string) error { return nil },
	Abort:    func(cx *ui.Cx, ref string) {},
}
