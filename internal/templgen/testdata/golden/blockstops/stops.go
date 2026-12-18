// Package blockstops holds a block per construct that stops it.
package blockstops

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

type Signup struct{ Email string }

var signup = ui.NewForm("templgenTest.blockstopsSignup", func(cx *ui.Cx, in Signup) error { return nil })

var results = ui.NewShard1("templgenTest.blockstopsResults", Results)

var prefix = "x"

type level int

func (l level) String() string { return "level" }

func upper(s string) string { return s + "!" }

var comp templ.Component

var later = ui.NewShard0("templgenTest.blockstopsLater", Later)

var early = ui.NewShard0("templgenTest.blockstopsEarly", Early)

type person struct {
	Name  string
	Email string
}

var people = []person{{Name: "ann", Email: "ann@example.com"}}

// written is a component written in Go.
func written() templ.Component { return comp }

// linkAttrs makes attributes in Go.
func linkAttrs() templ.Attributes { return templ.Attributes{"data-x": "y"} }

// modalOptions holds a component in a field.
type modalOptions struct {
	Title   string
	Actions templ.Component
}

// shownOptions holds a component in a field of a package variable, which
// no call builds.
var shownOptions = modalOptions{Title: "t", Actions: label("a")}
