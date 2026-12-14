// Package endpoints has handlers beside pages.
package endpoints

import (
	"io"
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

// write answers with the handler's name, the method and the arguments.
func write(w http.ResponseWriter, r *http.Request, name string, args ...string) {
	text := name + " " + r.Method
	for _, a := range args {
		text += " " + a
	}
	_, _ = io.WriteString(w, text)
}
