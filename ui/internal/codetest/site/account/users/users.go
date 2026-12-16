// Package users is the directory /account/users, without middleware of its
// own: behind that of account.
package users

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "usersOnlyConstant3b9d"

func init() {
	gen.RegisterScript("a0000003", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "users", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("a0000003.1", "users") }
