package rejected

import "github.com/yspoof/templstack/ui"

var (
	static   *ui.FileSet
	fileName string
)

// logo names a file in the body of a called function.
func logo() string { return static.URL("logo.png") }

// fileCases are file addresses the translator refuses.
func fileCases(local *ui.FileSet) []any {
	return []any{
		static.URL(fileName), // want "static.URL(fileName): the file's name is not a constant: return the URL from the resource (static.URL(name) in the resource's function), or write the constant name"
		logo(),               // want "in function logo: calling static.URL inside a called function: write it in the template"
		local.URL("a.png"),   // want "calling local.URL is not supported in a reactive expression"
	}
}
