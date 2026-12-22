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

// choiceInput holds a *int64, an optional value of a sized integer, which
// does not travel.
type choiceInput struct {
	Title        string
	PurchaseOnly *int64
}

var (
	choiceForm ui.Form[choiceInput]
	sizedForm  ui.Form[sizedInput]
	upload     ui.Form[uploadInput]
	formKey    string
)

// FormValues lists the uses of f.Values and f.At a render in the browser
// cannot make.
var FormValues = []any{
	upload.Values(uploadInput{}).Cover,                         // want "reads Cover of upload.Values(uploadInput{}), a file field, which does not reach the browser: show it from a resource"
	sizedForm.Values(sizedInput{}),                             // want "sizedForm.Values of rejected.sizedInput, whose input has no JavaScript form"
	choiceForm.Values(choiceInput{}),                           // want "choiceForm.Values of rejected.choiceInput, whose input has no JavaScript form (the field choiceInput.PurchaseOnly of type *int64)"
	signup.At(formKey).Error("Email"),                          // want "signup.At(formKey) in a reactive expression: bind the instance outside it"
	func() string { return signup.At(formKey).Error("Email") }, // want "signup.At(formKey) in a reactive expression"
}
