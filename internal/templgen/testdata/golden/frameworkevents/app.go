// Package frameworkevents has flash and failure handlers, and framework
// event names bound through on.Event.
package frameworkevents

import "github.com/yspoof/templstack/ui"

type SignUp struct{ Email string }

var signUp = ui.NewForm("templgenTest.signUp", func(cx *ui.Cx, in SignUp) error { return nil })

// LogError reports a failure to the server.
var LogError = ui.NewProc1("templgenTest.logError", func(cx *ui.Cx, status int) bool { return status != 0 })
