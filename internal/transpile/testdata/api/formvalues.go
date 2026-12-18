package api

import (
	"mime/multipart"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Upload is a form's input with a stored file field and a file field,
// which never travel: it travels without them.
type Upload struct {
	Title  string
	Doc    ui.StoredFile
	Avatar *multipart.FileHeader
}

var (
	upload ui.Form[Upload]
	upIn   Upload
)

// FormCases are the input and the instances of a form in a render the
// browser makes.
var FormCases = map[string]any{
	"formValues":        signup.Values(struct{ Email string }{Email: s}),
	"formValuesInExpr":  signup.Values(struct{ Email string }{}).Email + t,
	"formAt":            signup.At(s),
	"formAtComputedKey": signup.At(s + rx.Format(n)),
	"leftOutValues":     upload.Values(upIn).Title,
	"leftOutStoredRead": upload.Values(upIn).Doc.Name,
	"leftOutFileRead":   upload.Values(upIn).Avatar != nil,
	"leftOutPathRead":   upIn.Doc.Name,
	"leftOutLiteral":    Upload{Title: s, Doc: ui.StoredFile{Name: s}},
	"leftOutZero":       Upload{Title: s},
	"leftOutCompare":    upIn == Upload{},
}
