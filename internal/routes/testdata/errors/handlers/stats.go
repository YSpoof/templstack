package handlers

import (
	"net/http"

	"github.com/a-h/templ"
)

//templstack:page
func Stats() templ.Component { return nil }

//templstack:handler
func StatsAPI(w http.ResponseWriter, r *http.Request) {}
