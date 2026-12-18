package pages_test

// Upload widgets generic over their form's input, of the page's package and
// of kit, for two forms of different input types, and the page shown again
// after a refused submission of each (genericuploads.templ).
func init() {
	paths = append(paths, "/genericuploads",
		"POST /genericuploads?_form=pages.photo Caption=a%26b",
		"POST /genericuploads?_form=pages.doc Title=x%26y")
}
