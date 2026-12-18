//templstack:param id int
package id

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Profile renders on the server alone.
//
//templstack:page csr=false
func Profile(id int) templ.Component { return templ.Text("id.Profile " + strconv.Itoa(id)) }
