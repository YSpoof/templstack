package handlers

import (
	"net/http"

	"github.com/a-h/templ"
)

//templstack:handler get
func Lower(w http.ResponseWriter, r *http.Request) {}

//templstack:handler GET GET
func Twice(w http.ResponseWriter, r *http.Request) {}

//templstack:handler
func NoRequest(w http.ResponseWriter) {}

//templstack:handler
func Result(w http.ResponseWriter, r *http.Request) error { return nil }

//templstack:page
func Home() templ.Component { return nil }

//templstack:handler GET open
func SafeOpen(w http.ResponseWriter, r *http.Request) {}

//templstack:handler open POST
func OpenFirst(w http.ResponseWriter, r *http.Request) {}
