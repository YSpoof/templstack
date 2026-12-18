// Package gapsreads has pages whose reads stand in children, and pages
// that pass component values.
package gapsreads

import (
	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui"
)

var listRows = ui.NewResource1("gapsreads.list", func(cx *ui.Cx, q string) ([]string, error) { return []string{q}, nil })

// goWidget is a component written in Go.
func goWidget() templ.Component { return templ.Raw("<p>Go</p>") }
