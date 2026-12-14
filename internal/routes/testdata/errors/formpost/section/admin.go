// Package section is a directory parameter.
package section

import "net/http"

//templstack:param section string

// Admin takes the POST of /{section}/admin, which meets the POST that the
// page /users/{name} answers for its forms at /users/admin.
//
//templstack:handler POST
func Admin(w http.ResponseWriter, r *http.Request, section string) {}
