package forms

import "net/http"

//templstack:middleware
func Endpoint(w http.ResponseWriter, r *http.Request) {}

//templstack:middleware public
func Arguments(next http.Handler) http.Handler { return next }

type T struct{}

//templstack:middleware
func (T) Method(next http.Handler) http.Handler { return next }

//templstack:middleware
func Generic[T any](next http.Handler) http.Handler { return next }

//templstack:middleware

func Detached(next http.Handler) http.Handler { return next }

//templstack:middleware
func NoResult(next http.Handler) {}

//templstack:middleware
func HandlerFunc(next http.HandlerFunc) http.Handler { return next }
