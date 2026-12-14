package forms

import nethttp "net/http"

// A named import of net/http is read by its name; this one is right, but
// unexported below the root.
//
//templstack:middleware
func renamed(next nethttp.Handler) nethttp.Handler { return next }
