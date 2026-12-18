// Package innerreads has pages that render a component whose reads only
// rendering finds: in a row, in children, in a function literal, in the
// second operand of &&, or with its variadic parameter.
package innerreads

import "github.com/yspoof/templstack/ui"

var listRows = ui.NewResource1("innerreads.list", func(cx *ui.Cx, q string) ([]string, error) { return []string{q}, nil })
