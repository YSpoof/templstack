package integration

import (
	"github.com/yspoof/templstack/internal/integration/account"
	"github.com/yspoof/templstack/ui"
)

// password is the application's one password.
const password = "secret"

// checkPassword reports whether name may sign in with given.
//
// A test fixture: one shared password compared with ==. Real code looks the
// user up and compares given with the stored hash by a slow password hash
// (bcrypt, scrypt, argon2) in constant time, and limits the attempts.
func checkPassword(name, given string) bool {
	return name != "" && len(name) <= 40 && given == password
}

// localNext returns next when it is a path of this site, else "/". next
// comes from the visitor: anything else, such as //evil.example, would
// turn the sign-in into an open redirect.
func localNext(next string) string {
	if !ui.LocalPath(next) {
		return "/"
	}
	return next
}

// SignInInput is what the sign-in form sends.
type SignInInput struct {
	Name     string
	Password string
	// Next is the page to return to, which the account layout put in the
	// sign-in page's ?next=.
	Next string
}

// signIn signs the visitor in and redirects to Next. A wrong password is a
// form-level error, which the page shows. It works with JavaScript off: the
// browser posts the form and follows the 303.
var signIn = ui.NewForm("integration.signIn", func(cx *ui.Cx, in SignInInput) error {
	if !checkPassword(in.Name, in.Password) {
		return ui.Invalid("", "Wrong password.")
	}
	account.SignIn(cx, in.Name)
	cx.Redirect(localNext(in.Next))
	return nil
})

// signInByCall is the same sign-in as a procedure, beside the form: it
// redirects with cx.Redirect, so the statement after the call runs only for
// a wrong password, which returns false.
var signInByCall = ui.NewProc3("integration.signInByCall", func(cx *ui.Cx, name, password, next string) bool {
	if !checkPassword(name, password) {
		return false
	}
	account.SignIn(cx, name)
	cx.Redirect(localNext(next))
	return true
})
