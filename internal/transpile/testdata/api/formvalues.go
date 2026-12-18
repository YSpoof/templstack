package api

import "github.com/yspoof/templstack/rx"

// FormCases are the input and the instances of a form in a render the
// browser makes.
var FormCases = map[string]any{
	"formValues":        signup.Values(struct{ Email string }{Email: s}),
	"formValuesInExpr":  signup.Values(struct{ Email string }{}).Email + t,
	"formAt":            signup.At(s),
	"formAtComputedKey": signup.At(s + rx.Format(n)),
}
