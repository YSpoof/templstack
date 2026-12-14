// Package dotted has file names with dots: the URL segment is the name
// without its last extension.
package dotted

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("home") }
