// Package files holds a page more specific than the rest page.
package files

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func New() templ.Component { return templ.Text("files.New") }
