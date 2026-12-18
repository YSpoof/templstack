// Package staledecl is a route tree of templates that declare values from
// state in {{ }} statements: a value declared outside every block keeps the
// first render's value, so the generator warns where a block or a binding
// the browser renders again reads it, and only there.
package staledecl

import "github.com/yspoof/templstack/ui"

var posts = ui.NewResource0("staledecl.posts", func(cx *ui.Cx) (int, error) { return 2, nil })

var save = ui.NewProc1("staledecl.save", func(cx *ui.Cx, s string) string { return s })

// twice doubles n: a package function a view may call.
func twice(n int) int { return n * 2 }
