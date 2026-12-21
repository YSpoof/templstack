package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// password is the example's one password.
const password = "secret"

// SignIn is what the sign-in form sends. Password is written as
// <input type="password">, so a failure never gives it back.
type SignIn struct {
	Name     string
	Password string
}

// signInForm signs the visitor in and goes to /. It is public: the gate
// admits it at /login, and only there.
var signInForm = ui.NewForm("gate.signIn", func(cx *ui.Cx, in SignIn) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		return ui.Invalid("Name", "is required, at most 40 characters")
	}
	given, want := sha256.Sum256([]byte(in.Password)), sha256.Sum256([]byte(password))
	if subtle.ConstantTimeCompare(given[:], want[:]) != 1 {
		return ui.Invalid("Password", "is wrong")
	}
	signIn(cx, name)
	cx.Redirect("/")
	return nil
})

// Subscribe is what the newsletter form of /welcome sends.
type Subscribe struct {
	Email string
}

// subscribe takes an address for a newsletter (nothing is stored) and goes
// back to /welcome, which thanks the visitor. The gate admits it at /welcome,
// and only there.
var subscribe = ui.NewForm("gate.subscribe", func(cx *ui.Cx, in Subscribe) error {
	if !strings.Contains(in.Email, "@") || len(in.Email) > 200 {
		return ui.Invalid("Email", "is no address")
	}
	cx.Redirect("/welcome?thanks=true")
	return nil
})

// Rename is what the rename form of / sends.
type Rename struct {
	Name string
}

// renameForm changes the name of who is signed in. It is a form of the
// signed-in page: a page whose request ran the root's middleware accepts it,
// /login included, so the gate refuses it there for an anonymous visitor.
var renameForm = ui.NewForm("gate.rename", func(cx *ui.Cx, in Rename) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		return ui.Invalid("Name", "is required, at most 40 characters")
	}
	rename(cx, name)
	return nil
})

// signOutProc ends the session and sends the browser to /login, which says
// so. It is a procedure, so the layout's button works on every page.
var signOutProc = ui.NewProc0("gate.signOut", func(cx *ui.Cx) bool {
	signOut(cx)
	ui.Flash(cx, "info", "Signed out.")
	cx.Redirect("/login")
	return true
})

// viewer is who is signed in, read by / on the server and in the browser.
var viewer = ui.NewResource0("gate.viewer", func(cx *ui.Cx) (string, error) {
	return whoIs(cx), nil
})
