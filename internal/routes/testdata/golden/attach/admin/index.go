//templstack:attach github.com/yspoof/templstack/internal/routes/testdata/attachlib/ban

package admin

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// RequireAdmin guards the directory and the attached package ban.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler { return next }

//templstack:page
func Index() templ.Component { return templ.Text("admin.Index") }
