// Package beside has a handler file beside a directory of the same name,
// below a directory parameter: p/token/photos.go is /p/{token}/photos, and
// p/token/photos/photo/file.go is /p/{token}/photos/{photo}/file.
package beside

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("beside.Home") }
