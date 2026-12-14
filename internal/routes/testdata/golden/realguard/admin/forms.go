package admin

import "github.com/yspoof/templstack/ui"

// rename is a form of the guarded directory: submitted on /admin, behind
// RequireAdmin.
var rename = ui.NewForm("realguard.rename", func(cx *ui.Cx, in struct{ Name string }) error {
	cx.Redirect("/admin")
	return nil
})
