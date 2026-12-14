package api

import (
	"io"
	"net/http"
)

// ItemRead and ItemWrite share /api/item, with disjoint methods.
//
//templstack:handler GET
func ItemRead(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "item read") }

// ItemWrite writes the item.
//
//templstack:handler POST
func ItemWrite(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "item write") }
