package handlers

import "net/http"

//templstack:handler
func Generic[T any](w http.ResponseWriter, r *http.Request) {}

type T struct{}

//templstack:handler
func (T) Method(w http.ResponseWriter, r *http.Request) {}
