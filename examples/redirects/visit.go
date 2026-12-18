package main

import (
	"log"

	"github.com/yspoof/templstack/ui"
)

// An absolute destination must be of an origin the program admitted. A
// malformed origin admits nothing, so the error is checked at start-up.
func init() {
	if err := ui.AllowRedirect("https://pay.example"); err != nil {
		log.Fatal(err)
	}
}

// visit redirects the browser to next. next comes from the visitor, so it is
// used only when it is a path of this site: anything else, such as
// //evil.example, would make an open redirect, and the server refuses it.
var visit = ui.NewProc1("redirects.visit", func(cx *ui.Cx, next string) bool {
	if !ui.LocalPath(next) {
		next = "/"
	}
	cx.Redirect(next)
	return true
})

// checkout sends the visitor to the payment site. The text is never shown.
var checkout = ui.NewResource0("redirects.checkout", func(cx *ui.Cx) (string, error) {
	cx.Redirect("https://pay.example/checkout")
	return "", nil
})
