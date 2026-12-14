package dotted

import (
	"io"
	"net/http"
)

// TodosJSON is /todos.json, beside the page /todos.
//
//templstack:handler GET
func TodosJSON(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "todos.json") }
