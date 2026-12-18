package main

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// gone chooses the page's status: cx.Fail stops the render, and the error
// page answers with 410. The text is never shown.
var gone = ui.NewResource0("statuses.gone", func(cx *ui.Cx) (string, error) {
	cx.Fail(http.StatusGone)
	return "", nil
})
