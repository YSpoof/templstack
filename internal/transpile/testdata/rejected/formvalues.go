package rejected

import (
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
)

// uploadInput is the input of a form with a file field, which never
// travels: the input travels without it.
type uploadInput struct {
	Title string
	Cover *multipart.FileHeader
}

// sizedInput holds an int64, which does not travel.
type sizedInput struct {
	Size int64
}

var (
	sizedForm ui.Form[sizedInput]
	upload    ui.Form[uploadInput]
	formKey   string
)

// FormValues lists the uses of f.Values and f.At a render in the browser
// cannot make.
var FormValues = []any{
	upload.Values(uploadInput{}).Cover,                         // want "reads Cover of upload.Values(uploadInput{}), a file field, which does not reach the browser: show it from a resource"
	sizedForm.Values(sizedInput{}),                             // want "sizedForm.Values of rejected.sizedInput, whose input has no JavaScript form"
	signup.At(formKey).Error("Email"),                          // want "signup.At(formKey) in a reactive expression: bind the instance outside it"
	func() string { return signup.At(formKey).Error("Email") }, // want "signup.At(formKey) in a reactive expression"
}
