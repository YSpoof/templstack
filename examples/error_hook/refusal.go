package main

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// refusal is the decision of the page /refused: 403, which its resource
// takes with cx.Fail, an answer of the application, not a failure, so the
// hook is not told.
var refusal = ui.NewResource0("errorhook.refusal", func(cx *ui.Cx) (string, error) {
	cx.Fail(http.StatusForbidden)
	return "", nil
})
