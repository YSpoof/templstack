package twice

import "net/http"

//templstack:handler POST
func First(w http.ResponseWriter, r *http.Request) {}

//templstack:handler POST
func Second(w http.ResponseWriter, r *http.Request) {}
