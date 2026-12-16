package main

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui"
)

// Handler serves the page at / and the framework's browser files, which the
// page's @ui.Scripts() loads. Nothing else is served: there is no route tree,
// so there is no generated Handler either.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("GET /{$}", ui.Page(func(r *http.Request) templ.Component {
		return Hello()
	}))
	return mux
}
