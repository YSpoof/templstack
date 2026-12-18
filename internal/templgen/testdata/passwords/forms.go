package passwords

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// SignUp names no field in ui.Sensitive: its templates write Password,
// Secret, Code and every row's Pin as password inputs.
type SignUp struct {
	Email, Password, Secret, Code string
	Users                         []struct{ Name, Pin string }
}

// Login names its Password in ui.Sensitive already.
type Login struct{ Email, Password string }

var (
	signUp = ui.NewForm("passwords.signUp", func(cx *ui.Cx, in SignUp) error { return nil })
	login  = ui.NewForm("passwords.login", func(cx *ui.Cx, in Login) error { return nil }, ui.Sensitive("Password"))
)

// showPassword decides a branch the server does not render.
const showPassword = false

// computed returns a path the generator cannot follow.
func computed() string { return strings.ToUpper("secret")[:0] + "Secret" }
