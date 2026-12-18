// Package allowed has one csr=false page per construct that works without
// the browser runtime, each in its own file.
package allowed

import "github.com/yspoof/templstack/ui"

// Person is a form's value.
type Person struct{ Name string }

var rows = ui.NewResource1("allowed.rows", func(cx *ui.Cx, q string) ([]string, error) { return []string{q}, nil })

var signup = ui.NewForm("allowed.signup", func(cx *ui.Cx, in Person) error { return nil })

var inline = ui.NewShard0("allowed.inline", Later)

var save = ui.NewProc0("allowed.save", func(cx *ui.Cx) string { return "saved" })
